package store

import (
	"context"
	"encoding/json"
)

// GetSetting returns a settings value decoded into v.
func (s *Store) GetSetting(ctx context.Context, key string, v any) error {
	var raw []byte
	if err := s.pool.QueryRow(ctx, `SELECT value FROM settings WHERE key=$1`, key).Scan(&raw); err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

// AllSettings returns every setting as a key -> raw JSON map.
func (s *Store) AllSettings(ctx context.Context) (map[string]json.RawMessage, error) {
	rows, err := s.pool.Query(ctx, `SELECT key, value FROM settings ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]json.RawMessage{}
	for rows.Next() {
		var k string
		var v []byte
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = json.RawMessage(v)
	}
	return out, rows.Err()
}

func (s *Store) UpdateSetting(ctx context.Context, key string, value json.RawMessage) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO settings (key, value, updated_at) VALUES ($1, $2, now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`,
		key, []byte(value))
	return err
}

// VerificationConfig returns the current auto-hide thresholds.
func (s *Store) VerificationConfig(ctx context.Context) (autoHideHours, minReports int) {
	autoHideHours, minReports = 24, 2
	var cfg struct {
		AutoHideHours int `json:"autohide_hours"`
		MinReports    int `json:"min_reports"`
	}
	if err := s.GetSetting(ctx, "verification", &cfg); err == nil {
		if cfg.AutoHideHours > 0 {
			autoHideHours = cfg.AutoHideHours
		}
		if cfg.MinReports > 0 {
			minReports = cfg.MinReports
		}
	}
	return
}

// TrialDays returns the default trial length in days.
func (s *Store) TrialDays(ctx context.Context) int {
	var cfg struct {
		TrialDays int `json:"trial_days"`
	}
	if err := s.GetSetting(ctx, "subscription", &cfg); err == nil && cfg.TrialDays > 0 {
		return cfg.TrialDays
	}
	return 30
}
