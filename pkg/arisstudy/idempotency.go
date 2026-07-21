package arisstudy

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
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

type IdempotencyOperation struct {
	ID          ID
	Scope       string
	Key         string
	RequestHash string
	ClaimToken  string
}

const idempotencyPendingLease = 20 * time.Minute

var (
	ErrIdempotencyConflict  = errors.New("idempotency key was already used for a different request")
	ErrIdempotencyPending   = errors.New("an identical request with this idempotency key is still in progress")
	ErrIdempotencyClaimLost = errors.New("idempotency claim is no longer owned by this request")
)

func (s Store) ClaimIdempotency(scope, key, requestHash, claimToken string, at time.Time) (IdempotencyResult, bool, error) {
	if err := validateIdempotencyInput(scope, key, requestHash); err != nil {
		return IdempotencyResult{}, false, err
	}
	if err := validateIdempotencyClaimToken(claimToken); err != nil {
		return IdempotencyResult{}, false, err
	}
	db, err := s.database()
	if err != nil {
		return IdempotencyResult{}, false, err
	}
	result, err := db.Exec(`
		INSERT INTO idempotency_records(
			scope, idempotency_key, request_hash, claim_token, state, created_at, updated_at
		) VALUES (?, ?, ?, ?, 'pending', ?, ?)
		ON CONFLICT(scope, idempotency_key) DO NOTHING`,
		scope, key, requestHash, claimToken, formatSQLTime(at), formatSQLTime(at),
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

	var storedHash, storedClaimToken, state, headerJSON, updatedAtRaw string
	var status int
	var body []byte
	err = db.QueryRow(`
		SELECT request_hash, claim_token, state, status_code, response_headers_json, response_body, updated_at
		FROM idempotency_records
		WHERE scope = ? AND idempotency_key = ?`, scope, key).
		Scan(&storedHash, &storedClaimToken, &state, &status, &headerJSON, &body, &updatedAtRaw)
	if err != nil {
		return IdempotencyResult{}, false, err
	}
	if storedHash != requestHash {
		return IdempotencyResult{}, false, ErrIdempotencyConflict
	}
	switch state {
	case "completed":
		headers := map[string][]string{}
		if err := json.Unmarshal([]byte(headerJSON), &headers); err != nil {
			return IdempotencyResult{}, false, fmt.Errorf("decode stored idempotency headers: %w", err)
		}
		return IdempotencyResult{StatusCode: status, Header: headers, Body: body, Completed: true}, false, nil
	case "committed":
		updatedAt, parseErr := parseSQLTime(updatedAtRaw)
		if parseErr != nil {
			return IdempotencyResult{}, false, fmt.Errorf("parse committed idempotency time: %w", parseErr)
		}
		if storedClaimToken != "" && updatedAt.Add(idempotencyPendingLease).After(at) {
			return IdempotencyResult{}, false, ErrIdempotencyPending
		}
		if storedClaimToken != "" {
			fenced, fenceErr := db.Exec(`
				UPDATE idempotency_records
				SET claim_token = '', updated_at = ?
				WHERE scope = ? AND idempotency_key = ? AND request_hash = ?
					AND state = 'committed' AND claim_token = ? AND updated_at = ?`,
				formatSQLTime(at), scope, key, requestHash, storedClaimToken, updatedAtRaw,
			)
			if fenceErr != nil {
				return IdempotencyResult{}, false, fenceErr
			}
			count, fenceErr := fenced.RowsAffected()
			if fenceErr != nil {
				return IdempotencyResult{}, false, fenceErr
			}
			if count != 1 {
				return IdempotencyResult{}, false, ErrIdempotencyPending
			}
		}
		return committedIdempotencyRecovery(), false, nil
	case "pending":
		updatedAt, parseErr := parseSQLTime(updatedAtRaw)
		if parseErr != nil {
			return IdempotencyResult{}, false, fmt.Errorf("parse idempotency claim time: %w", parseErr)
		}
		if updatedAt.Add(idempotencyPendingLease).After(at) {
			return IdempotencyResult{}, false, ErrIdempotencyPending
		}
		claimed, claimErr := db.Exec(`
			UPDATE idempotency_records
			SET claim_token = ?, updated_at = ?
			WHERE scope = ? AND idempotency_key = ? AND request_hash = ?
				AND state = 'pending' AND claim_token = ? AND updated_at = ?`,
			claimToken, formatSQLTime(at), scope, key, requestHash, storedClaimToken, updatedAtRaw,
		)
		if claimErr != nil {
			return IdempotencyResult{}, false, claimErr
		}
		count, claimErr := claimed.RowsAffected()
		if claimErr != nil {
			return IdempotencyResult{}, false, claimErr
		}
		if count != 1 {
			return IdempotencyResult{}, false, ErrIdempotencyPending
		}
		return IdempotencyResult{}, true, nil
	default:
		return IdempotencyResult{}, false, fmt.Errorf("invalid idempotency state %q", state)
	}
}

func (s Store) CompleteIdempotency(scope, key, requestHash, claimToken string, result IdempotencyResult, at time.Time) error {
	if err := validateIdempotencyInput(scope, key, requestHash); err != nil {
		return err
	}
	if err := validateIdempotencyClaimToken(claimToken); err != nil {
		return err
	}
	if result.StatusCode < 100 || result.StatusCode > 599 {
		return errors.New("idempotency response status is invalid")
	}
	headers, err := json.Marshal(result.Header)
	if err != nil {
		return err
	}
	body := result.Body
	if body == nil {
		body = []byte{}
	}
	db, err := s.database()
	if err != nil {
		return err
	}
	updated, err := db.Exec(`
		UPDATE idempotency_records
		SET state = 'completed', status_code = ?, response_headers_json = ?,
			response_body = ?, claim_token = '', updated_at = ?
		WHERE scope = ? AND idempotency_key = ? AND request_hash = ? AND claim_token = ?
			AND state IN ('pending', 'committed')`,
		result.StatusCode, string(headers), body, formatSQLTime(at), scope, key, requestHash, claimToken,
	)
	if err != nil {
		return err
	}
	count, err := updated.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrIdempotencyClaimLost
	}
	return nil
}

func (s Store) SealIdempotency(scope, key, requestHash, claimToken string, at time.Time) error {
	if err := validateIdempotencyInput(scope, key, requestHash); err != nil {
		return err
	}
	if err := validateIdempotencyClaimToken(claimToken); err != nil {
		return err
	}
	db, err := s.database()
	if err != nil {
		return err
	}
	_, err = db.Exec(`
		UPDATE idempotency_records
		SET claim_token = '', updated_at = ?
		WHERE scope = ? AND idempotency_key = ? AND request_hash = ?
			AND claim_token = ? AND state = 'committed'`,
		formatSQLTime(at), scope, key, requestHash, claimToken,
	)
	return err
}

func commitIdempotencyMutation(tx *sql.Tx, operation IdempotencyOperation, at time.Time) error {
	if err := operation.Validate(); err != nil {
		return err
	}
	updated, err := tx.Exec(`
		UPDATE idempotency_records
		SET state = 'committed', updated_at = ?
		WHERE scope = ? AND idempotency_key = ? AND request_hash = ? AND claim_token = ?
			AND state IN ('pending', 'committed')`,
		formatSQLTime(at), operation.Scope, operation.Key, operation.RequestHash, operation.ClaimToken,
	)
	if err != nil {
		return err
	}
	count, err := updated.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrIdempotencyClaimLost
	}
	return nil
}

func (operation IdempotencyOperation) Validate() error {
	if err := validateIdempotencyInput(operation.Scope, operation.Key, operation.RequestHash); err != nil {
		return err
	}
	if err := validateIdempotencyClaimToken(operation.ClaimToken); err != nil {
		return err
	}
	if operation.ID != idempotencyOperationID(operation.Scope, operation.Key) {
		return errors.New("idempotency operation id does not match its scope and key")
	}
	return nil
}

func idempotencyOperationID(scope, key string) ID {
	digest := sha256.Sum256([]byte(scope + "\n" + key))
	return ID("op_" + hex.EncodeToString(digest[:]))
}

func committedIdempotencyRecovery() IdempotencyResult {
	body, _ := json.Marshal(map[string]any{
		"error":               "operation committed but its original response is unavailable; refresh current state",
		"code":                "idempotency_response_unavailable",
		"operation_committed": true,
	})
	return IdempotencyResult{
		StatusCode: http.StatusConflict,
		Header: map[string][]string{
			"Content-Type":       {"application/json; charset=utf-8"},
			"Idempotency-Status": {"committed"},
		},
		Body: body,
	}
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

func validateIdempotencyClaimToken(claimToken string) error {
	if strings.TrimSpace(claimToken) == "" || len(claimToken) > 200 {
		return errors.New("idempotency claim token is required and must be at most 200 characters")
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
