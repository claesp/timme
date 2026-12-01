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
	err := s.db.QueryRowContext(ctx, "SELECT reference_id FROM user_profile WHERE username=?", user).Scan(&p.ID)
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
		err = s.db.QueryRowContext(ctx, "SELECT reference_id FROM user_profile WHERE username=?", user).Scan(&p.ID)
		return p, translate(err)
	}
	return p, domain.ErrDuplicateReferenceID
}

// SaveProfile binds an editable ID to a fixed authenticated username.
func (s *Store) SaveProfile(ctx context.Context, user string, p domain.UserProfile) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO user_profile(username, reference_id) VALUES(?, ?)
		ON CONFLICT(username) DO UPDATE SET reference_id=excluded.reference_id`, user, p.ID)
	return translate(err)
}
