package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"timme/internal/domain"
)

// Profile creates an initial ID once, without changing the SSH identity.
func (s *Store) Profile(ctx context.Context, user string) (domain.UserProfile, error) {
	var p domain.UserProfile
	err := s.db.QueryRowContext(ctx, "SELECT reference_id, time_interval FROM user_profile WHERE username=?", user).
		Scan(&p.ID, &p.TimeInterval)
	if err == nil {
		return p, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return p, translate(err)
	}
	for range 32 {
		id, err := domain.NewReferenceID()
		if err != nil {
			return p, err
		}
		_, err = s.db.ExecContext(ctx, `INSERT INTO user_profile(username, reference_id) VALUES(?, ?)
			ON CONFLICT(username) DO NOTHING`, user, id)
		if errors.Is(translate(err), domain.ErrDuplicateReferenceID) {
			continue
		}
		if err != nil {
			return p, translate(err)
		}
		err = s.db.QueryRowContext(ctx, "SELECT reference_id, time_interval FROM user_profile WHERE username=?", user).
			Scan(&p.ID, &p.TimeInterval)
		return p, translate(err)
	}
	return p, domain.ErrDuplicateReferenceID
}

// SaveProfile stores personal settings for a fixed authenticated username.
func (s *Store) SaveProfile(ctx context.Context, user string, p domain.UserProfile) error {
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO user_profile(username, reference_id, time_interval) VALUES(?, ?, ?)
		ON CONFLICT(username) DO UPDATE SET
			reference_id=excluded.reference_id, time_interval=excluded.time_interval`,
		user,
		p.ID,
		p.TimeInterval,
	)
	return translate(err)
}
