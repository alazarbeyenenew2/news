package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// ReportResult describes the effect of a user's "not available" report.
type ReportResult struct {
	VerificationID string
	FirstReport    bool // true when this opened a new verification round
	ReportCount    int
}

// AddReport records a user's "not available" report for a product, opening a
// new verification round if none is open. The first report in a round should
// trigger a notification to the pharmacy owner (see ReportResult.FirstReport).
func (s *Store) AddReport(ctx context.Context, productID string, reporterTelegramID int64, autoHideHours int) (*ReportResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var verID string
	first := false
	err = tx.QueryRow(ctx,
		`SELECT id FROM verifications WHERE product_id=$1 AND status='open'`, productID).Scan(&verID)
	if err != nil {
		if err != pgx.ErrNoRows {
			return nil, err
		}
		// Open a new round.
		if err := tx.QueryRow(ctx, `
			INSERT INTO verifications (product_id, status, report_count, deadline_at)
			VALUES ($1, 'open', 0, now() + make_interval(hours => $2))
			RETURNING id`, productID, autoHideHours).Scan(&verID); err != nil {
			return nil, err
		}
		first = true
	}

	// Record the report (one per reporter per round).
	ct, err := tx.Exec(ctx, `
		INSERT INTO reports (verification_id, product_id, reporter_telegram_id)
		VALUES ($1,$2,$3) ON CONFLICT (verification_id, reporter_telegram_id) DO NOTHING`,
		verID, productID, reporterTelegramID)
	if err != nil {
		return nil, err
	}

	var count int
	if ct.RowsAffected() > 0 {
		if err := tx.QueryRow(ctx, `
			UPDATE verifications SET report_count = (
				SELECT count(*) FROM reports WHERE verification_id = $1
			) WHERE id = $1 RETURNING report_count`, verID).Scan(&count); err != nil {
			return nil, err
		}
	} else {
		if err := tx.QueryRow(ctx,
			`SELECT report_count FROM verifications WHERE id=$1`, verID).Scan(&count); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &ReportResult{VerificationID: verID, FirstReport: first, ReportCount: count}, nil
}

// OwnerRespond resolves the open verification for a product. haveIt=true keeps
// the product visible; haveIt=false marks it out of stock (deactivated + hidden).
func (s *Store) OwnerRespond(ctx context.Context, productID string, haveIt bool) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	status := "out_of_stock"
	if haveIt {
		status = "confirmed"
	}
	if _, err := tx.Exec(ctx, `
		UPDATE verifications SET status=$2, resolved_at=now()
		WHERE product_id=$1 AND status='open'`, productID, status); err != nil {
		return err
	}
	if !haveIt {
		if _, err := tx.Exec(ctx, `
			UPDATE products SET is_active=false, auto_hidden=true, updated_at=now()
			WHERE id=$1`, productID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// AutoHidden identifies a product hidden by the auto-hide sweep, with the owner
// to notify.
type AutoHidden struct {
	ProductID       string
	ProductName     string
	PharmacyName    string
	OwnerTelegramID int64
}

// AutoHideSweep hides products whose open verification passed its deadline with
// at least minReports distinct reporters and no owner response. Returns the
// affected products so owners can be notified. Run on a schedule.
func (s *Store) AutoHideSweep(ctx context.Context, minReports int) ([]AutoHidden, error) {
	rows, err := s.pool.Query(ctx, `
		WITH due AS (
			SELECT v.id, v.product_id
			FROM verifications v
			WHERE v.status='open' AND v.deadline_at <= now() AND v.report_count >= $1
		), hidden AS (
			UPDATE verifications v SET status='auto_hidden', resolved_at=now()
			FROM due WHERE v.id = due.id RETURNING v.product_id
		), prod AS (
			UPDATE products p SET is_active=false, auto_hidden=true, updated_at=now()
			FROM hidden WHERE p.id = hidden.product_id RETURNING p.id, p.pharmacy_id
		)
		SELECT prod.id,
		       coalesce(nullif(p.custom_name,''), m.generic_name, 'product'),
		       ph.name, ph.owner_telegram_id
		FROM prod
		JOIN products p ON p.id = prod.id
		JOIN pharmacies ph ON ph.id = prod.pharmacy_id
		LEFT JOIN medicines m ON m.id = p.medicine_id`, minReports)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AutoHidden
	for rows.Next() {
		var a AutoHidden
		if err := rows.Scan(&a.ProductID, &a.ProductName, &a.PharmacyName, &a.OwnerTelegramID); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ReportSummary is an admin view of recent verification activity per product.
type ReportSummary struct {
	ProductID    string `json:"product_id"`
	ProductName  string `json:"product_name"`
	PharmacyID   string `json:"pharmacy_id"`
	PharmacyName string `json:"pharmacy_name"`
	Status       string `json:"status"`
	ReportCount  int    `json:"report_count"`
	OpenedAt     string `json:"opened_at"`
}

func (s *Store) ListVerifications(ctx context.Context, limit int) ([]ReportSummary, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT v.product_id,
		       coalesce(nullif(p.custom_name,''), m.generic_name, 'product'),
		       ph.id, ph.name, v.status, v.report_count, v.opened_at::text
		FROM verifications v
		JOIN products p ON p.id = v.product_id
		JOIN pharmacies ph ON ph.id = p.pharmacy_id
		LEFT JOIN medicines m ON m.id = p.medicine_id
		ORDER BY v.opened_at DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ReportSummary{}
	for rows.Next() {
		var r ReportSummary
		if err := rows.Scan(&r.ProductID, &r.ProductName, &r.PharmacyID, &r.PharmacyName,
			&r.Status, &r.ReportCount, &r.OpenedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ProductOwner returns the owning pharmacy name + owner Telegram id for a
// product, used when sending verification notifications.
func (s *Store) ProductOwner(ctx context.Context, productID string) (name, pharmacyName string, ownerTelegramID int64, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT coalesce(nullif(p.custom_name,''), m.generic_name, 'product'),
		       ph.name, ph.owner_telegram_id
		FROM products p
		JOIN pharmacies ph ON ph.id = p.pharmacy_id
		LEFT JOIN medicines m ON m.id = p.medicine_id
		WHERE p.id = $1`, productID).Scan(&name, &pharmacyName, &ownerTelegramID)
	return
}
