package profile

import (
	"context"
	"database/sql"
)

// PostgresStore persists profiles to auth.user_profiles.
type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

const upsertProfileSQL = `
INSERT INTO auth.user_profiles (user_id, username, email, first_name, last_name, yandex_id, source, raw_attributes, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (user_id) DO UPDATE SET
	username = EXCLUDED.username,
	email = EXCLUDED.email,
	first_name = EXCLUDED.first_name,
	last_name = EXCLUDED.last_name,
	yandex_id = COALESCE(EXCLUDED.yandex_id, auth.user_profiles.yandex_id),
	source = EXCLUDED.source,
	raw_attributes = COALESCE(EXCLUDED.raw_attributes, auth.user_profiles.raw_attributes),
	updated_at = EXCLUDED.updated_at;
`

func (s *PostgresStore) Save(ctx context.Context, p *Profile) error {
	rawJSON, _ := p.RawAttrsJSON()
	var rawVal interface{} = nil
	if len(rawJSON) > 0 {
		rawVal = rawJSON
	}
	_, err := s.db.ExecContext(ctx, upsertProfileSQL,
		p.UserID, p.Username, p.Email, p.FirstName, p.LastName,
		p.YandexID, p.Source, rawVal, p.UpdatedAt,
	)
	return err
}
