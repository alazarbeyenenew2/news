package store

import "context"

// LogSearch records a search for analytics (most-searched, demand gaps).
func (s *Store) LogSearch(ctx context.Context, query string, matchedMedicineID *string, telegramID *int64, lat, lng *float64, results int) {
	_, _ = s.pool.Exec(ctx, `
		INSERT INTO search_logs (query_text, matched_medicine_id, telegram_id, lat, lng, results_count)
		VALUES ($1,$2,$3,$4,$5,$6)`, query, matchedMedicineID, telegramID, lat, lng, results)
}

type QueryCount struct {
	Query string `json:"query"`
	Count int    `json:"count"`
}

// MostSearched returns the most frequent queries in the last `days` days.
func (s *Store) MostSearched(ctx context.Context, days, limit int) ([]QueryCount, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT lower(query_text) AS q, count(*) AS c
		FROM search_logs
		WHERE created_at > now() - make_interval(days => $1)
		GROUP BY lower(query_text) ORDER BY c DESC LIMIT $2`, days, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanQueryCounts(rows)
}

// NotFound returns queries that returned zero results (unmet demand).
func (s *Store) NotFound(ctx context.Context, days, limit int) ([]QueryCount, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT lower(query_text) AS q, count(*) AS c
		FROM search_logs
		WHERE created_at > now() - make_interval(days => $1) AND results_count = 0
		GROUP BY lower(query_text) ORDER BY c DESC LIMIT $2`, days, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanQueryCounts(rows)
}

func scanQueryCounts(rows rowScanner) ([]QueryCount, error) {
	out := []QueryCount{}
	for rows.Next() {
		var qc QueryCount
		if err := rows.Scan(&qc.Query, &qc.Count); err != nil {
			return nil, err
		}
		out = append(out, qc)
	}
	return out, rows.Err()
}

// Overview is the headline metrics block for the admin dashboard.
type Overview struct {
	PharmaciesTotal    int     `json:"pharmacies_total"`
	PharmaciesApproved int     `json:"pharmacies_approved"`
	PharmaciesListed   int     `json:"pharmacies_listed"`
	PharmaciesPending  int     `json:"pharmacies_pending"`
	PayingPharmacies   int     `json:"paying_pharmacies"`
	TrialPharmacies    int     `json:"trial_pharmacies"`
	RevenueTotal       float64 `json:"revenue_total"`
	Revenue30d         float64 `json:"revenue_30d"`
	Searches30d        int     `json:"searches_30d"`
	ProductsActive     int     `json:"products_active"`
}

func (s *Store) Overview(ctx context.Context) (*Overview, error) {
	var o Overview
	err := s.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM pharmacies),
			(SELECT count(*) FROM pharmacies WHERE status='approved'),
			(SELECT count(*) FROM pharmacies WHERE is_listed),
			(SELECT count(*) FROM pharmacies WHERE status='pending'),
			(SELECT count(*) FROM subscriptions WHERE status='active'),
			(SELECT count(*) FROM subscriptions WHERE status='trial'),
			(SELECT coalesce(sum(amount),0) FROM payments WHERE status='success'),
			(SELECT coalesce(sum(amount),0) FROM payments WHERE status='success' AND paid_at > now() - interval '30 days'),
			(SELECT count(*) FROM search_logs WHERE created_at > now() - interval '30 days'),
			(SELECT count(*) FROM products WHERE is_active AND NOT auto_hidden)`,
	).Scan(&o.PharmaciesTotal, &o.PharmaciesApproved, &o.PharmaciesListed, &o.PharmaciesPending,
		&o.PayingPharmacies, &o.TrialPharmacies, &o.RevenueTotal, &o.Revenue30d,
		&o.Searches30d, &o.ProductsActive)
	if err != nil {
		return nil, err
	}
	return &o, nil
}
