package aristutor

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type IdempotencyResult struct {
	StatusCode int                 `json:"status_code"`
	Header     map[string][]string `json:"header,omitempty"`
	Body       []byte              `json:"body,omitempty"`
	Completed  bool                `json:"completed"`
}

var (
	ErrIdempotencyConflict = errors.New("idempotency key was already used for a different request")
	ErrIdempotencyPending  = errors.New("an identical request with this idempotency key is still in progress")
)

func (s Store) ClaimIdempotency(scope, key, requestHash string, at time.Time) (IdempotencyResult, bool, error) {
	if err := validateIdempotencyInput(scope, key, requestHash); err != nil {
		return IdempotencyResult{}, false, err
	}
	db, err := s.database()
	if err != nil {
		return IdempotencyResult{}, false, err
	}
	result, err := db.Exec(`
		INSERT INTO idempotency_records(
			scope, idempotency_key, request_hash, state, created_at, updated_at
		) VALUES (?, ?, ?, 'pending', ?, ?)
		ON CONFLICT(scope, idempotency_key) DO NOTHING`,
		scope, key, requestHash, formatSQLTime(at), formatSQLTime(at),
	)
	if err != nil {
		return IdempotencyResult{}, false, err
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return IdempotencyResult{}, false, err
	}
	if inserted == 1 {
		return IdempotencyResult{}, true, nil
	}

	var storedHash, state, headerJSON string
	var status int
	var body []byte
	err = db.QueryRow(`
		SELECT request_hash, state, status_code, response_headers_json, response_body
		FROM idempotency_records
		WHERE scope = ? AND idempotency_key = ?`, scope, key).
		Scan(&storedHash, &state, &status, &headerJSON, &body)
	if err != nil {
		return IdempotencyResult{}, false, err
	}
	if storedHash != requestHash {
		return IdempotencyResult{}, false, ErrIdempotencyConflict
	}
	if state != "completed" {
		return IdempotencyResult{}, false, ErrIdempotencyPending
	}
	headers := map[string][]string{}
	if err := json.Unmarshal([]byte(headerJSON), &headers); err != nil {
		return IdempotencyResult{}, false, fmt.Errorf("decode stored idempotency headers: %w", err)
	}
	return IdempotencyResult{StatusCode: status, Header: headers, Body: body, Completed: true}, false, nil
}

func (s Store) CompleteIdempotency(scope, key, requestHash string, result IdempotencyResult, at time.Time) error {
	if err := validateIdempotencyInput(scope, key, requestHash); err != nil {
		return err
	}
	if result.StatusCode < 100 || result.StatusCode > 599 {
		return errors.New("idempotency response status is invalid")
	}
	headers, err := json.Marshal(result.Header)
	if err != nil {
		return err
	}
	db, err := s.database()
	if err != nil {
		return err
	}
	updated, err := db.Exec(`
		UPDATE idempotency_records
		SET state = 'completed', status_code = ?, response_headers_json = ?,
			response_body = ?, updated_at = ?
		WHERE scope = ? AND idempotency_key = ? AND request_hash = ? AND state = 'pending'`,
		result.StatusCode, string(headers), result.Body, formatSQLTime(at), scope, key, requestHash,
	)
	if err != nil {
		return err
	}
	count, err := updated.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.New("idempotency claim is no longer pending")
	}
	return nil
}

func (s Store) ReleaseIdempotency(scope, key, requestHash string) error {
	if err := validateIdempotencyInput(scope, key, requestHash); err != nil {
		return err
	}
	db, err := s.database()
	if err != nil {
		return err
	}
	_, err = db.Exec(`
		DELETE FROM idempotency_records
		WHERE scope = ? AND idempotency_key = ? AND request_hash = ? AND state = 'pending'`,
		scope, key, requestHash,
	)
	return err
}

func validateIdempotencyInput(scope, key, requestHash string) error {
	if strings.TrimSpace(scope) == "" || len(scope) > 500 {
		return errors.New("idempotency scope is required and must be at most 500 characters")
	}
	if strings.TrimSpace(key) == "" || len(key) > 200 {
		return errors.New("idempotency key is required and must be at most 200 characters")
	}
	if len(requestHash) != 64 {
		return errors.New("idempotency request hash must be SHA-256")
	}
	return nil
}

func copyReplayHeaders(destination http.Header, source map[string][]string) {
	for name, values := range source {
		for _, value := range values {
			destination.Add(name, value)
		}
	}
}

// The sql import is intentionally exercised here so modernc SQLite errors can
// still be recognized by callers without leaking driver-specific codes.
func isMissingIdempotencyRecord(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
