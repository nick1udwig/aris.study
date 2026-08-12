package arisstudy

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	IntroductoryPriceAmountCents int64 = 1000
	IntroductoryPriceCurrency          = "usd"
	IntroductoryPriceInterval          = "month"
	billingUsernameMetadataKey         = "aris_study_username"
)

type DeploymentEnvironment string

const (
	EnvironmentDevelopment DeploymentEnvironment = "development"
	EnvironmentStaging     DeploymentEnvironment = "staging"
	EnvironmentProduction  DeploymentEnvironment = "production"
)

type BillingMode string

const (
	BillingModeBypass BillingMode = "bypass"
	BillingModeTest   BillingMode = "test"
	BillingModeLive   BillingMode = "live"
)

const (
	BillingStatusUnpaid            = "unpaid"
	BillingStatusIncomplete        = "incomplete"
	BillingStatusIncompleteExpired = "incomplete_expired"
	BillingStatusTrialing          = "trialing"
	BillingStatusActive            = "active"
	BillingStatusPastDue           = "past_due"
	BillingStatusCanceled          = "canceled"
	BillingStatusPaused            = "paused"
	BillingStatusBypassed          = "bypassed"
)

var (
	ErrSubscriptionRequired       = errors.New("an active subscription is required")
	ErrSubscriptionAlreadyActive  = errors.New("this account already has an active subscription")
	ErrBillingPortalUnavailable   = errors.New("billing management is unavailable until Stripe creates a customer")
	ErrBillingCheckoutUnavailable = errors.New("resolve the existing subscription in billing management before starting another checkout")
	ErrBillingAccountUnavailable  = errors.New("a password account is required to start billing")
)

type BillingConfig struct {
	Environment   DeploymentEnvironment
	Mode          BillingMode
	PublicURL     string
	StripeAPIKey  string
	PriceID       string
	WebhookSecret string
}

func (config BillingConfig) normalized() (BillingConfig, error) {
	config.Environment = DeploymentEnvironment(strings.ToLower(strings.TrimSpace(string(config.Environment))))
	config.Mode = BillingMode(strings.ToLower(strings.TrimSpace(string(config.Mode))))
	config.PublicURL = strings.TrimRight(strings.TrimSpace(config.PublicURL), "/")
	config.StripeAPIKey = strings.TrimSpace(config.StripeAPIKey)
	config.PriceID = strings.TrimSpace(config.PriceID)
	config.WebhookSecret = strings.TrimSpace(config.WebhookSecret)
	if config.Environment == "" {
		config.Environment = EnvironmentDevelopment
	}
	if config.Mode == "" {
		if config.Environment == EnvironmentProduction {
			config.Mode = BillingModeLive
		} else {
			config.Mode = BillingModeBypass
		}
	}
	switch config.Environment {
	case EnvironmentDevelopment, EnvironmentStaging, EnvironmentProduction:
	default:
		return BillingConfig{}, fmt.Errorf("environment must be development, staging, or production")
	}
	switch config.Mode {
	case BillingModeBypass, BillingModeTest, BillingModeLive:
	default:
		return BillingConfig{}, fmt.Errorf("billing mode must be bypass, test, or live")
	}
	if config.Environment == EnvironmentProduction && config.Mode != BillingModeLive {
		return BillingConfig{}, errors.New("production requires live Stripe billing")
	}
	if config.Environment != EnvironmentProduction && config.Mode == BillingModeLive {
		return BillingConfig{}, errors.New("live Stripe billing is restricted to production; use test mode outside production")
	}
	if config.Mode == BillingModeBypass {
		if config.Environment == EnvironmentProduction {
			return BillingConfig{}, errors.New("billing bypass is forbidden in production")
		}
		return config, nil
	}
	if config.PublicURL == "" {
		return BillingConfig{}, errors.New("Stripe billing requires a public URL")
	}
	publicURL, err := url.Parse(config.PublicURL)
	if err != nil || publicURL.Host == "" || (publicURL.Scheme != "http" && publicURL.Scheme != "https") ||
		publicURL.User != nil || publicURL.RawQuery != "" || publicURL.Fragment != "" {
		return BillingConfig{}, errors.New("public URL must be an absolute HTTP(S) origin or path without query or fragment")
	}
	if config.Environment != EnvironmentDevelopment && publicURL.Scheme != "https" {
		return BillingConfig{}, errors.New("staging and production Stripe billing require an HTTPS public URL")
	}
	if config.PriceID == "" || !strings.HasPrefix(config.PriceID, "price_") {
		return BillingConfig{}, errors.New("STRIPE_PRICE_ID must be a Stripe Price ID beginning with price_")
	}
	if config.WebhookSecret == "" || !strings.HasPrefix(config.WebhookSecret, "whsec_") {
		return BillingConfig{}, errors.New("STRIPE_WEBHOOK_SECRET must begin with whsec_")
	}
	keyPrefix := "_test_"
	if config.Mode == BillingModeLive {
		keyPrefix = "_live_"
	}
	if !(strings.HasPrefix(config.StripeAPIKey, "sk"+keyPrefix) || strings.HasPrefix(config.StripeAPIKey, "rk"+keyPrefix)) {
		return BillingConfig{}, fmt.Errorf("%s billing requires a matching Stripe secret or restricted API key", config.Mode)
	}
	return config, nil
}

type BillingPrice struct {
	ID            string
	Active        bool
	Livemode      bool
	Currency      string
	UnitAmount    int64
	Type          string
	Interval      string
	IntervalCount int64
}

type billingCheckoutRequest struct {
	Username       string
	CustomerID     string
	PriceID        string
	SuccessURL     string
	CancelURL      string
	IdempotencyKey string
}

type billingPortalRequest struct {
	CustomerID     string
	ReturnURL      string
	IdempotencyKey string
}

type billingSubscriptionItem struct {
	PriceID          string
	CurrentPeriodEnd time.Time
}

type billingWebhookEvent struct {
	ID                 string
	Type               string
	CreatedAt          time.Time
	Livemode           bool
	Username           string
	CustomerID         string
	SubscriptionID     string
	PaymentStatus      string
	SubscriptionStatus string
	CancelAtPeriodEnd  bool
	SubscriptionItems  []billingSubscriptionItem
}

type billingGateway interface {
	RetrievePrice(context.Context, string) (BillingPrice, error)
	CreateCheckout(context.Context, billingCheckoutRequest) (string, error)
	CreatePortal(context.Context, billingPortalRequest) (string, error)
	ParseWebhook(payload []byte, signature, secret string) (billingWebhookEvent, error)
}

type BillingManager struct {
	store   Store
	config  BillingConfig
	gateway billingGateway
}

func (manager *BillingManager) Environment() DeploymentEnvironment {
	if manager == nil {
		return EnvironmentDevelopment
	}
	return manager.config.Environment
}

func (manager *BillingManager) Mode() BillingMode {
	if manager == nil {
		return BillingModeBypass
	}
	return manager.config.Mode
}

func NewBillingManager(ctx context.Context, store Store, config BillingConfig) (*BillingManager, error) {
	normalized, err := config.normalized()
	if err != nil {
		return nil, err
	}
	var gateway billingGateway
	if normalized.Mode != BillingModeBypass {
		gateway = newStripeBillingGateway(normalized.StripeAPIKey)
	}
	return newBillingManagerWithGateway(ctx, store, normalized, gateway)
}

func newBillingManagerWithGateway(ctx context.Context, store Store, config BillingConfig, gateway billingGateway) (*BillingManager, error) {
	normalized, err := config.normalized()
	if err != nil {
		return nil, err
	}
	manager := &BillingManager{store: store, config: normalized, gateway: gateway}
	if normalized.Mode == BillingModeBypass {
		return manager, nil
	}
	if gateway == nil {
		return nil, errors.New("Stripe billing gateway is required")
	}
	price, err := gateway.RetrievePrice(ctx, normalized.PriceID)
	if err != nil {
		return nil, fmt.Errorf("retrieve Stripe introductory price: %w", err)
	}
	if price.ID != normalized.PriceID {
		return nil, errors.New("Stripe returned a different Price than STRIPE_PRICE_ID")
	}
	if err := validateIntroductoryPrice(price, normalized.Mode == BillingModeLive); err != nil {
		return nil, err
	}
	return manager, nil
}

func validateIntroductoryPrice(price BillingPrice, wantLive bool) error {
	if !price.Active {
		return errors.New("Stripe introductory Price must be active")
	}
	if price.Livemode != wantLive {
		return fmt.Errorf("Stripe Price mode does not match configured billing mode")
	}
	if price.Currency != IntroductoryPriceCurrency || price.UnitAmount != IntroductoryPriceAmountCents ||
		price.Type != "recurring" || price.Interval != IntroductoryPriceInterval || price.IntervalCount != 1 {
		return errors.New("Stripe Price must be a recurring USD $10.00 price billed every month")
	}
	return nil
}

type BillingStatusResponse struct {
	Environment        DeploymentEnvironment `json:"environment"`
	Mode               BillingMode           `json:"mode"`
	SubscriptionStatus string                `json:"subscription_status"`
	AccessGranted      bool                  `json:"access_granted"`
	CanCheckout        bool                  `json:"can_checkout"`
	CanManage          bool                  `json:"can_manage"`
	CurrentPeriodEnd   string                `json:"current_period_end,omitempty"`
	CancelAtPeriodEnd  bool                  `json:"cancel_at_period_end,omitempty"`
	IntroductoryPrice  BillingPriceResponse  `json:"introductory_price"`
}

type BillingPriceResponse struct {
	AmountCents  int64  `json:"amount_cents"`
	Currency     string `json:"currency"`
	Interval     string `json:"interval"`
	Introductory bool   `json:"introductory"`
}

func bypassBillingStatus() BillingStatusResponse {
	return BillingStatusResponse{
		Environment: EnvironmentDevelopment, Mode: BillingModeBypass,
		SubscriptionStatus: BillingStatusBypassed, AccessGranted: true,
		IntroductoryPrice: introductoryPriceResponse(),
	}
}

func introductoryPriceResponse() BillingPriceResponse {
	return BillingPriceResponse{
		AmountCents: IntroductoryPriceAmountCents, Currency: IntroductoryPriceCurrency,
		Interval: IntroductoryPriceInterval, Introductory: true,
	}
}

func (manager *BillingManager) Status(learnerID ID) (BillingStatusResponse, error) {
	if manager == nil || manager.config.Mode == BillingModeBypass {
		status := bypassBillingStatus()
		if manager != nil {
			status.Environment = manager.config.Environment
		}
		return status, nil
	}
	record, found, err := manager.store.billingAccountForLearner(learnerID)
	if err != nil {
		return BillingStatusResponse{}, err
	}
	if !found {
		record.Status = BillingStatusUnpaid
	}
	access := record.Status == BillingStatusActive && record.PriceID == manager.config.PriceID
	return BillingStatusResponse{
		Environment: manager.config.Environment, Mode: manager.config.Mode,
		SubscriptionStatus: defaultBillingStatus(record.Status), AccessGranted: access,
		CanCheckout: canStartCheckout(record), CanManage: record.CustomerID != "",
		CurrentPeriodEnd:  formatOptionalBillingTime(record.CurrentPeriodEnd),
		CancelAtPeriodEnd: record.CancelAtPeriodEnd,
		IntroductoryPrice: introductoryPriceResponse(),
	}, nil
}

func defaultBillingStatus(status string) string {
	if strings.TrimSpace(status) == "" {
		return BillingStatusUnpaid
	}
	return status
}

func canStartCheckout(record billingAccountRecord) bool {
	if record.Username == "" {
		return false
	}
	switch defaultBillingStatus(record.Status) {
	case BillingStatusUnpaid, BillingStatusCanceled, BillingStatusIncompleteExpired:
		return true
	default:
		return false
	}
}

func (manager *BillingManager) CreateCheckout(ctx context.Context, learnerID ID, idempotencyKey string) (string, error) {
	if manager == nil || manager.config.Mode == BillingModeBypass {
		return "", ErrSubscriptionAlreadyActive
	}
	record, found, err := manager.store.billingAccountForLearner(learnerID)
	if err != nil {
		return "", err
	}
	if !found || record.Username == "" {
		return "", ErrBillingAccountUnavailable
	}
	status, err := manager.Status(learnerID)
	if err != nil {
		return "", err
	}
	if status.AccessGranted {
		return "", ErrSubscriptionAlreadyActive
	}
	if !canStartCheckout(record) {
		return "", ErrBillingCheckoutUnavailable
	}
	return manager.gateway.CreateCheckout(ctx, billingCheckoutRequest{
		Username: record.Username, CustomerID: record.CustomerID, PriceID: manager.config.PriceID,
		SuccessURL: manager.returnURL("success"), CancelURL: manager.returnURL("cancelled"),
		IdempotencyKey: strings.TrimSpace(idempotencyKey),
	})
}

func (manager *BillingManager) CreatePortal(ctx context.Context, learnerID ID, idempotencyKey string) (string, error) {
	if manager == nil || manager.config.Mode == BillingModeBypass {
		return "", ErrBillingPortalUnavailable
	}
	record, found, err := manager.store.billingAccountForLearner(learnerID)
	if err != nil {
		return "", err
	}
	if !found || record.CustomerID == "" {
		return "", ErrBillingPortalUnavailable
	}
	return manager.gateway.CreatePortal(ctx, billingPortalRequest{
		CustomerID: record.CustomerID, ReturnURL: manager.config.PublicURL + "/",
		IdempotencyKey: strings.TrimSpace(idempotencyKey),
	})
}

func (manager *BillingManager) returnURL(result string) string {
	parsed, _ := url.Parse(manager.config.PublicURL + "/")
	query := parsed.Query()
	query.Set("checkout", result)
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func (manager *BillingManager) ProcessWebhook(payload []byte, signature string, at time.Time) (bool, error) {
	if manager == nil || manager.config.Mode == BillingModeBypass || manager.gateway == nil {
		return false, errors.New("Stripe webhooks are unavailable in billing bypass mode")
	}
	event, err := manager.gateway.ParseWebhook(payload, signature, manager.config.WebhookSecret)
	if err != nil {
		return false, err
	}
	if event.ID == "" {
		return false, errors.New("Stripe webhook event has no ID")
	}
	if event.Livemode != (manager.config.Mode == BillingModeLive) {
		return false, errors.New("Stripe webhook event mode does not match the deployment billing mode")
	}
	var update *billingWebhookUpdate
	switch event.Type {
	case "checkout.session.completed":
		// A completed Checkout Session does not include trustworthy expanded
		// Price data by default. Wait for the signed subscription event below,
		// which proves that the configured Price is actually on the subscription.
	case "customer.subscription.created", "customer.subscription.updated", "customer.subscription.deleted":
		if strings.TrimSpace(event.SubscriptionID) == "" {
			return false, errors.New("Stripe subscription webhook has no subscription ID")
		}
		priceID, periodEnd := matchingSubscriptionItem(event.SubscriptionItems, manager.config.PriceID)
		if priceID != manager.config.PriceID {
			username := strings.TrimSpace(event.Username)
			if username != "" {
				record, found, lookupErr := manager.store.billingAccountForUsername(username)
				if lookupErr != nil {
					return false, lookupErr
				}
				if !found || (record.SubscriptionID != "" && record.SubscriptionID != event.SubscriptionID) {
					break
				}
			} else {
				record, found, lookupErr := manager.store.billingAccountForSubscription(event.SubscriptionID)
				if lookupErr != nil {
					return false, lookupErr
				}
				if !found {
					break
				}
				event.Username = record.Username
			}
		}
		status := event.SubscriptionStatus
		if event.Type == "customer.subscription.deleted" {
			status = BillingStatusCanceled
		}
		update = &billingWebhookUpdate{
			Username: strings.TrimSpace(event.Username), CustomerID: event.CustomerID,
			SubscriptionID: event.SubscriptionID, PriceID: priceID, Status: status,
			CurrentPeriodEnd: periodEnd, CancelAtPeriodEnd: event.CancelAtPeriodEnd,
			EventCreatedAt: event.CreatedAt,
		}
	}
	return manager.store.applyBillingWebhookEvent(event.ID, event.Type, event.CreatedAt, update, at)
}

func matchingSubscriptionItem(items []billingSubscriptionItem, priceID string) (string, time.Time) {
	for _, item := range items {
		if item.PriceID == priceID {
			return item.PriceID, item.CurrentPeriodEnd
		}
	}
	if len(items) > 0 {
		return items[0].PriceID, items[0].CurrentPeriodEnd
	}
	return "", time.Time{}
}

func formatOptionalBillingTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}
