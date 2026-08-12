package arisstudy

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type billingAccountRecord struct {
	Username          string
	LearnerID         ID
	CustomerID        string
	SubscriptionID    string
	PriceID           string
	Status            string
	CurrentPeriodEnd  time.Time
	CancelAtPeriodEnd bool
	EventCreatedAt    time.Time
}

type billingWebhookUpdate struct {
	Username          string
	CustomerID        string
	SubscriptionID    string
	PriceID           string
	Status            string
	CurrentPeriodEnd  time.Time
	CancelAtPeriodEnd bool
	EventCreatedAt    time.Time
}

func (s Store) billingAccountForLearner(learnerID ID) (billingAccountRecord, bool, error) {
	db, err := s.database()
	if err != nil {
		return billingAccountRecord{}, false, err
	}
	return scanBillingAccount(db.QueryRow(`
		SELECT accounts.username, accounts.learner_id,
			COALESCE(billing.stripe_customer_id, ''),
			COALESCE(billing.stripe_subscription_id, ''),
			COALESCE(billing.stripe_price_id, ''),
			COALESCE(billing.subscription_status, 'unpaid'),
			COALESCE(billing.current_period_end, ''),
			COALESCE(billing.cancel_at_period_end, 0),
			COALESCE(billing.last_event_created_at, '')
		FROM user_accounts AS accounts
		LEFT JOIN billing_accounts AS billing ON billing.username = accounts.username
		WHERE accounts.learner_id = ?`, learnerID,
	), billingAccountRecord{LearnerID: learnerID, Status: BillingStatusUnpaid}, "load billing account")
}

func (s Store) billingAccountForUsername(username string) (billingAccountRecord, bool, error) {
	if username == "" {
		return billingAccountRecord{}, false, nil
	}
	db, err := s.database()
	if err != nil {
		return billingAccountRecord{}, false, err
	}
	return scanBillingAccount(db.QueryRow(`
		SELECT accounts.username, accounts.learner_id,
			COALESCE(billing.stripe_customer_id, ''),
			COALESCE(billing.stripe_subscription_id, ''),
			COALESCE(billing.stripe_price_id, ''),
			COALESCE(billing.subscription_status, 'unpaid'),
			COALESCE(billing.current_period_end, ''),
			COALESCE(billing.cancel_at_period_end, 0),
			COALESCE(billing.last_event_created_at, '')
		FROM user_accounts AS accounts
		LEFT JOIN billing_accounts AS billing ON billing.username = accounts.username
		WHERE accounts.username = ?`, username,
	), billingAccountRecord{Username: username, Status: BillingStatusUnpaid}, "load billing username")
}

func (s Store) billingAccountForSubscription(subscriptionID string) (billingAccountRecord, bool, error) {
	if subscriptionID == "" {
		return billingAccountRecord{}, false, nil
	}
	db, err := s.database()
	if err != nil {
		return billingAccountRecord{}, false, err
	}
	return scanBillingAccount(db.QueryRow(`
		SELECT billing.username, accounts.learner_id, billing.stripe_customer_id,
			billing.stripe_subscription_id, billing.stripe_price_id,
			billing.subscription_status, billing.current_period_end,
			billing.cancel_at_period_end, billing.last_event_created_at
		FROM billing_accounts AS billing
		JOIN user_accounts AS accounts ON accounts.username = billing.username
		WHERE billing.stripe_subscription_id = ?`, subscriptionID,
	), billingAccountRecord{SubscriptionID: subscriptionID}, "load billing subscription")
}

type billingRowScanner interface {
	Scan(dest ...any) error
}

func scanBillingAccount(row billingRowScanner, missing billingAccountRecord, operation string) (billingAccountRecord, bool, error) {
	var record billingAccountRecord
	var currentPeriodEnd, eventCreatedAt string
	var cancelAtPeriodEnd int
	err := row.Scan(
		&record.Username, &record.LearnerID, &record.CustomerID, &record.SubscriptionID,
		&record.PriceID, &record.Status, &currentPeriodEnd, &cancelAtPeriodEnd, &eventCreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return missing, false, nil
	}
	if err != nil {
		return billingAccountRecord{}, false, fmt.Errorf("%s: %w", operation, err)
	}
	if currentPeriodEnd != "" {
		record.CurrentPeriodEnd, err = parseSQLTime(currentPeriodEnd)
		if err != nil {
			return billingAccountRecord{}, false, err
		}
	}
	if eventCreatedAt != "" {
		record.EventCreatedAt, err = parseSQLTime(eventCreatedAt)
		if err != nil {
			return billingAccountRecord{}, false, err
		}
	}
	record.CancelAtPeriodEnd = cancelAtPeriodEnd != 0
	return record, true, nil
}

func (s Store) applyBillingWebhookEvent(eventID, eventType string, eventCreatedAt time.Time, update *billingWebhookUpdate, processedAt time.Time) (bool, error) {
	db, err := s.database()
	if err != nil {
		return false, err
	}
	tx, err := db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	result, err := tx.Exec(`
		INSERT INTO stripe_webhook_events(id, event_type, event_created_at, processed_at)
		VALUES (?, ?, ?, ?) ON CONFLICT(id) DO NOTHING`, eventID, eventType, formatSQLTime(eventCreatedAt), formatSQLTime(processedAt))
	if err != nil {
		return false, fmt.Errorf("record Stripe webhook event: %w", err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if inserted == 0 {
		return false, nil
	}
	if update == nil {
		return true, tx.Commit()
	}
	username := update.Username
	if username == "" && update.CustomerID != "" {
		err = tx.QueryRow(`SELECT username FROM billing_accounts WHERE stripe_customer_id = ?`, update.CustomerID).Scan(&username)
		if errors.Is(err, sql.ErrNoRows) {
			return true, tx.Commit()
		}
		if err != nil {
			return false, fmt.Errorf("resolve Stripe customer account: %w", err)
		}
	}
	if username == "" {
		return true, tx.Commit()
	}
	var exists int
	if err := tx.QueryRow(`SELECT CASE WHEN EXISTS(SELECT 1 FROM user_accounts WHERE username = ?) THEN 1 ELSE 0 END`, username).Scan(&exists); err != nil {
		return false, fmt.Errorf("inspect webhook account: %w", err)
	}
	if exists == 0 {
		return true, tx.Commit()
	}
	eventTime := update.EventCreatedAt
	if eventTime.IsZero() {
		eventTime = eventCreatedAt
	}
	_, err = tx.Exec(`
		INSERT INTO billing_accounts(
			username, stripe_customer_id, stripe_subscription_id, stripe_price_id,
			subscription_status, current_period_end, cancel_at_period_end,
			last_event_created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(username) DO UPDATE SET
			stripe_customer_id = CASE WHEN excluded.stripe_customer_id <> '' THEN excluded.stripe_customer_id ELSE billing_accounts.stripe_customer_id END,
			stripe_subscription_id = CASE WHEN excluded.stripe_subscription_id <> '' THEN excluded.stripe_subscription_id ELSE billing_accounts.stripe_subscription_id END,
			stripe_price_id = excluded.stripe_price_id,
			subscription_status = excluded.subscription_status,
			current_period_end = CASE WHEN excluded.current_period_end <> '' THEN excluded.current_period_end ELSE billing_accounts.current_period_end END,
			cancel_at_period_end = excluded.cancel_at_period_end,
			last_event_created_at = excluded.last_event_created_at,
			updated_at = excluded.updated_at
		WHERE billing_accounts.last_event_created_at = '' OR billing_accounts.last_event_created_at <= excluded.last_event_created_at`,
		username, update.CustomerID, update.SubscriptionID, update.PriceID,
		defaultBillingStatus(update.Status), formatOptionalSQLTime(update.CurrentPeriodEnd), boolInt(update.CancelAtPeriodEnd),
		formatSQLTime(eventTime), formatSQLTime(processedAt),
	)
	if err != nil {
		return false, fmt.Errorf("apply Stripe billing state: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func formatOptionalSQLTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return formatSQLTime(value)
}
