package arisstudy

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type userAccountRecord struct {
	Username           string
	LearnerID          ID
	TenantID           ID
	PasswordHash       string
	OnboardingRequired bool
}

func (s Store) userAccount(username string) (userAccountRecord, error) {
	db, err := s.database()
	if err != nil {
		return userAccountRecord{}, err
	}
	var account userAccountRecord
	err = db.QueryRow(`
		SELECT accounts.username, accounts.learner_id, learners.tenant_id, accounts.password_hash,
			accounts.onboarding_required
		FROM user_accounts AS accounts
		JOIN learners ON learners.id = accounts.learner_id
		WHERE accounts.username = ?`, username,
	).Scan(&account.Username, &account.LearnerID, &account.TenantID, &account.PasswordHash, &account.OnboardingRequired)
	if errors.Is(err, sql.ErrNoRows) {
		return userAccountRecord{}, ErrInvalidCredentials
	}
	if err != nil {
		return userAccountRecord{}, fmt.Errorf("load user account: %w", err)
	}
	return account, nil
}

func (s Store) userAccountExists(username string) (bool, error) {
	db, err := s.database()
	if err != nil {
		return false, err
	}
	var exists int
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM user_accounts WHERE username = ?)`, username).Scan(&exists); err != nil {
		return false, fmt.Errorf("inspect user account: %w", err)
	}
	return exists != 0, nil
}

func (s Store) learnerExists(learnerID ID) (bool, error) {
	db, err := s.database()
	if err != nil {
		return false, err
	}
	var exists int
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM learners WHERE id = ?)`, learnerID).Scan(&exists); err != nil {
		return false, fmt.Errorf("inspect learner: %w", err)
	}
	return exists != 0, nil
}

func (s Store) createUserAccount(username string, learnerID ID, passwordHash string, onboardingRequired bool, at time.Time) error {
	db, err := s.database()
	if err != nil {
		return err
	}
	_, err = db.Exec(`
		INSERT INTO user_accounts(username, learner_id, password_hash, created_at, password_changed_at, onboarding_required)
		VALUES (?, ?, ?, ?, ?, ?)`,
		username, learnerID, passwordHash, formatSQLTime(at), formatSQLTime(at), boolInt(onboardingRequired),
	)
	if err == nil {
		return nil
	}
	if strings.Contains(strings.ToLower(err.Error()), "unique constraint failed") {
		return ErrAccountExists
	}
	return fmt.Errorf("create user account: %w", err)
}

func (s Store) createAuthSession(tokenSHA256, username string, createdAt, expiresAt time.Time) error {
	db, err := s.database()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM auth_sessions WHERE expires_at <= ?`, formatSQLTime(createdAt)); err != nil {
		return fmt.Errorf("remove expired authentication sessions: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO auth_sessions(token_sha256, username, created_at, expires_at)
		VALUES (?, ?, ?, ?)`,
		tokenSHA256, username, formatSQLTime(createdAt), formatSQLTime(expiresAt),
	); err != nil {
		return fmt.Errorf("create authentication session: %w", err)
	}
	return tx.Commit()
}

func (s Store) accountForAuthSession(tokenSHA256 string, at time.Time) (userAccountRecord, error) {
	db, err := s.database()
	if err != nil {
		return userAccountRecord{}, err
	}
	var account userAccountRecord
	var expiresAt string
	err = db.QueryRow(`
		SELECT accounts.username, accounts.learner_id, learners.tenant_id, accounts.onboarding_required,
			sessions.expires_at
		FROM auth_sessions AS sessions
		JOIN user_accounts AS accounts ON accounts.username = sessions.username
		JOIN learners ON learners.id = accounts.learner_id
		WHERE sessions.token_sha256 = ?`, tokenSHA256,
	).Scan(&account.Username, &account.LearnerID, &account.TenantID, &account.OnboardingRequired, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return userAccountRecord{}, ErrUnauthenticated
	}
	if err != nil {
		return userAccountRecord{}, fmt.Errorf("load authentication session: %w", err)
	}
	expires, err := parseSQLTime(expiresAt)
	if err != nil {
		return userAccountRecord{}, err
	}
	if !at.Before(expires) {
		_ = s.deleteAuthSession(tokenSHA256)
		return userAccountRecord{}, ErrUnauthenticated
	}
	return account, nil
}

func (s Store) deleteAuthSession(tokenSHA256 string) error {
	db, err := s.database()
	if err != nil {
		return err
	}
	if _, err := db.Exec(`DELETE FROM auth_sessions WHERE token_sha256 = ?`, tokenSHA256); err != nil {
		return fmt.Errorf("delete authentication session: %w", err)
	}
	return nil
}
