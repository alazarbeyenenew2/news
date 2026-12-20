package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/medicine-finder/backend/internal/domain"
)

func (s *Store) GetSubscription(ctx context.Context, pharmacyID string) (*domain.Subscription, error) {
	const q = `
		SELECT id, pharmacy_id, status, trial_ends_at, current_period_end, grace_until
		FROM subscriptions WHERE pharmacy_id = $1`
	var sub domain.Subscription
	err := s.pool.QueryRow(ctx, q, pharmacyID).Scan(
		&sub.ID, &sub.PharmacyID, &sub.Status, &sub.TrialEndsAt, &sub.CurrentPeriodEnd, &sub.GraceUntil)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &sub, nil
}

// RecomputeListing sets pharmacies.is_listed for one pharmacy from its approval
// status and subscription window (including the configured grace period).
func (s *Store) RecomputeListing(ctx context.Context, pharmacyID string) error {
	graceDays := s.graceDays(ctx)
	_, err := s.pool.Exec(ctx, `
		UPDATE pharmacies ph SET is_listed = (
			ph.status = 'approved' AND EXISTS (
				SELECT 1 FROM subscriptions sub
				WHERE sub.pharmacy_id = ph.id
				  AND sub.status <> 'canceled'
				  AND now() < COALESCE(
				        greatest(sub.trial_ends_at, sub.current_period_end),
				        sub.trial_ends_at, sub.current_period_end
				      ) + make_interval(days => $2)
			)
		), updated_at = now()
		WHERE ph.id = $1`, pharmacyID, graceDays)
	return err
}

// EnforcementSweep updates subscription status labels and recomputes listing
// for all pharmacies. Returns the IDs of pharmacies that just became unlisted,
// so callers can notify their owners. Run this on a schedule (e.g. hourly).
func (s *Store) EnforcementSweep(ctx context.Context) ([]string, error) {
	graceDays := s.graceDays(ctx)

	// Label transitions: trial/active whose window has ended (grace not yet
	// over) -> past_due; past grace -> expired.
	if _, err := s.pool.Exec(ctx, `
		UPDATE subscriptions SET
			status = CASE
				WHEN now() >= COALESCE(greatest(trial_ends_at, current_period_end),
				                       trial_ends_at, current_period_end)
				             + make_interval(days => $1) THEN 'expired'
				WHEN now() >= COALESCE(greatest(trial_ends_at, current_period_end),
				                       trial_ends_at, current_period_end) THEN 'past_due'
				ELSE status END,
			grace_until = COALESCE(greatest(trial_ends_at, current_period_end),
			                       trial_ends_at, current_period_end)
			              + make_interval(days => $1),
			updated_at = now()
		WHERE status IN ('trial','active','past_due')`, graceDays); err != nil {
		return nil, err
	}

	// Recompute listing for everyone and capture those flipping true -> false.
	rows, err := s.pool.Query(ctx, `
		WITH computed AS (
			SELECT ph.id, ph.is_listed AS was_listed,
				(ph.status = 'approved' AND EXISTS (
					SELECT 1 FROM subscriptions sub
					WHERE sub.pharmacy_id = ph.id AND sub.status <> 'canceled'
					  AND now() < COALESCE(greatest(sub.trial_ends_at, sub.current_period_end),
					                       sub.trial_ends_at, sub.current_period_end)
					              + make_interval(days => $1)
				)) AS now_listed
			FROM pharmacies ph
		)
		UPDATE pharmacies ph SET is_listed = c.now_listed, updated_at = now()
		FROM computed c
		WHERE ph.id = c.id AND ph.is_listed <> c.now_listed
		RETURNING ph.id, c.was_listed`, graceDays)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var unlisted []string
	for rows.Next() {
		var id string
		var wasListed bool
		if err := rows.Scan(&id, &wasListed); err != nil {
			return nil, err
		}
		if wasListed { // was listed, now not
			unlisted = append(unlisted, id)
		}
	}
	return unlisted, rows.Err()
}

// SetTrial sets (or extends) a pharmacy's trial to end trialDays from now.
func (s *Store) SetTrial(ctx context.Context, pharmacyID string, trialDays int) error {
	if _, err := s.pool.Exec(ctx, `
		UPDATE subscriptions
		SET status = 'trial', trial_ends_at = now() + make_interval(days => $2),
		    grace_until = NULL, updated_at = now()
		WHERE pharmacy_id = $1`, pharmacyID, trialDays); err != nil {
		return err
	}
	return s.RecomputeListing(ctx, pharmacyID)
}

// RecordSuccessfulPayment stores a successful payment and extends the
// subscription by one month from the later of now and the current period end.
func (s *Store) RecordSuccessfulPayment(ctx context.Context, p *domain.Payment) (*domain.Payment, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var (
		start, end time.Time
	)
	if err := tx.QueryRow(ctx, `
		SELECT greatest(now(), COALESCE(current_period_end, now())) AS start_ts`,
	).Scan(&start); err != nil {
		return nil, err
	}
	end = start.AddDate(0, 1, 0)

	var out domain.Payment
	if err := tx.QueryRow(ctx, `
		INSERT INTO payments (pharmacy_id, provider, provider_ref, amount, currency,
		                      status, period_start, period_end, receipt_url, paid_at)
		VALUES ($1,$2,$3,$4,$5,'success',$6,$7,$8, now())
		RETURNING id, pharmacy_id, provider, coalesce(provider_ref,''), amount, currency,
		          status, period_start, period_end, coalesce(receipt_url,''), paid_at, created_at`,
		p.PharmacyID, p.Provider, nz(p.ProviderRef), p.Amount, orDefault(p.Currency, "ETB"),
		start, end, nz(p.ReceiptURL),
	).Scan(&out.ID, &out.PharmacyID, &out.Provider, &out.ProviderRef, &out.Amount, &out.Currency,
		&out.Status, &out.PeriodStart, &out.PeriodEnd, &out.ReceiptURL, &out.PaidAt, &out.CreatedAt); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE subscriptions
		SET status = 'active', current_period_end = $2, grace_until = NULL, updated_at = now()
		WHERE pharmacy_id = $1`, p.PharmacyID, end); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	if err := s.RecomputeListing(ctx, p.PharmacyID); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Store) ListPayments(ctx context.Context, pharmacyID string, limit int) ([]domain.Payment, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, pharmacy_id, provider, coalesce(provider_ref,''), amount, currency,
		       status, period_start, period_end, coalesce(receipt_url,''), paid_at, created_at
		FROM payments WHERE pharmacy_id = $1 ORDER BY created_at DESC LIMIT $2`, pharmacyID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Payment{}
	for rows.Next() {
		var p domain.Payment
		if err := rows.Scan(&p.ID, &p.PharmacyID, &p.Provider, &p.ProviderRef, &p.Amount,
			&p.Currency, &p.Status, &p.PeriodStart, &p.PeriodEnd, &p.ReceiptURL, &p.PaidAt, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) graceDays(ctx context.Context) int {
	var days int
	err := s.pool.QueryRow(ctx,
		`SELECT COALESCE((value->>'grace_days')::int, 3) FROM settings WHERE key = 'subscription'`,
	).Scan(&days)
	if err != nil {
		return 3
	}
	return days
}

func orDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
