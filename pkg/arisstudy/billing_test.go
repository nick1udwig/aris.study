package arisstudy

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stripe/stripe-go/v86"
)

type stubBillingGateway struct {
	price           BillingPrice
	priceErr        error
	checkoutURL     string
	checkoutRequest billingCheckoutRequest
	checkoutErr     error
	portalURL       string
	portalRequest   billingPortalRequest
	portalErr       error
	webhook         billingWebhookEvent
	webhookErr      error
}

func (gateway *stubBillingGateway) RetrievePrice(context.Context, string) (BillingPrice, error) {
	return gateway.price, gateway.priceErr
}

func (gateway *stubBillingGateway) CreateCheckout(_ context.Context, request billingCheckoutRequest) (string, error) {
	gateway.checkoutRequest = request
	return gateway.checkoutURL, gateway.checkoutErr
}

func (gateway *stubBillingGateway) CreatePortal(_ context.Context, request billingPortalRequest) (string, error) {
	gateway.portalRequest = request
	return gateway.portalURL, gateway.portalErr
}

func (gateway *stubBillingGateway) ParseWebhook([]byte, string, string) (billingWebhookEvent, error) {
	return gateway.webhook, gateway.webhookErr
}

func validTestBillingPrice() BillingPrice {
	return BillingPrice{
		ID: "price_introductory", Active: true, Currency: "usd", UnitAmount: 1000,
		Type: "recurring", Interval: "month", IntervalCount: 1,
	}
}

func testBillingConfig() BillingConfig {
	return BillingConfig{
		Environment: EnvironmentStaging, Mode: BillingModeTest,
		PublicURL: "https://staging.aris.study", StripeAPIKey: "sk_test_example",
		PriceID: "price_introductory", WebhookSecret: "whsec_example",
	}
}

func newTestBillingManager(t *testing.T, store Store, gateway *stubBillingGateway) *BillingManager {
	t.Helper()
	if gateway.price.ID == "" && gateway.priceErr == nil {
		gateway.price = validTestBillingPrice()
	}
	manager, err := newBillingManagerWithGateway(context.Background(), store, testBillingConfig(), gateway)
	if err != nil {
		t.Fatal(err)
	}
	return manager
}

func TestBillingConfigurationSeparatesBypassTestAndProductionLiveModes(t *testing.T) {
	for _, test := range []struct {
		name     string
		config   BillingConfig
		wantMode BillingMode
		wantErr  string
	}{
		{name: "development defaults to bypass", config: BillingConfig{}, wantMode: BillingModeBypass},
		{name: "staging defaults to bypass", config: BillingConfig{Environment: EnvironmentStaging}, wantMode: BillingModeBypass},
		{name: "production defaults to live but needs Stripe", config: BillingConfig{Environment: EnvironmentProduction, PublicURL: "https://aris.study"}, wantErr: "STRIPE_PRICE_ID"},
		{name: "production cannot bypass", config: BillingConfig{Environment: EnvironmentProduction, Mode: BillingModeBypass}, wantErr: "production requires live"},
		{name: "staging cannot use live money", config: BillingConfig{Environment: EnvironmentStaging, Mode: BillingModeLive}, wantErr: "restricted to production"},
		{name: "staging requires HTTPS", config: BillingConfig{
			Environment: EnvironmentStaging, Mode: BillingModeTest, PublicURL: "http://staging.aris.study",
			StripeAPIKey: "sk_test_example", PriceID: "price_test", WebhookSecret: "whsec_test",
		}, wantErr: "require an HTTPS"},
		{name: "test key cannot back live", config: BillingConfig{
			Environment: EnvironmentProduction, Mode: BillingModeLive, PublicURL: "https://aris.study",
			StripeAPIKey: "sk_test_wrong", PriceID: "price_live", WebhookSecret: "whsec_live",
		}, wantErr: "matching Stripe"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.config.normalized()
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("normalized() error = %v, want containing %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Mode != test.wantMode {
				t.Fatalf("mode = %q, want %q", got.Mode, test.wantMode)
			}
		})
	}
}

func TestBillingManagerRejectsAnythingButVerifiedMonthlyTenDollarPrice(t *testing.T) {
	for _, test := range []struct {
		name  string
		alter func(*BillingPrice)
	}{
		{name: "inactive", alter: func(price *BillingPrice) { price.Active = false }},
		{name: "wrong ID", alter: func(price *BillingPrice) { price.ID = "price_other" }},
		{name: "live mismatch", alter: func(price *BillingPrice) { price.Livemode = true }},
		{name: "wrong amount", alter: func(price *BillingPrice) { price.UnitAmount = 999 }},
		{name: "wrong currency", alter: func(price *BillingPrice) { price.Currency = "eur" }},
		{name: "wrong interval", alter: func(price *BillingPrice) { price.Interval = "year" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			price := validTestBillingPrice()
			test.alter(&price)
			_, err := newBillingManagerWithGateway(context.Background(), newTestStore(t), testBillingConfig(), &stubBillingGateway{price: price})
			if err == nil {
				t.Fatal("invalid Stripe price was accepted")
			}
		})
	}
}

func TestStripeWebhooksDriveDurableSubscriptionAccessAndBillingLinks(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	sessions := NewSessionAuthenticator(store, false)
	if _, err := sessions.RegisterLearner(service, "learner", clientPasswordHashForTest("password")); err != nil {
		t.Fatal(err)
	}
	gateway := &stubBillingGateway{
		price: validTestBillingPrice(), checkoutURL: "https://checkout.stripe.test/session",
		portalURL: "https://billing.stripe.test/session",
	}
	manager := newTestBillingManager(t, store, gateway)

	status, err := manager.Status("learner")
	if err != nil {
		t.Fatal(err)
	}
	if status.AccessGranted || !status.CanCheckout || status.CanManage || status.SubscriptionStatus != BillingStatusUnpaid {
		t.Fatalf("new account billing status = %+v", status)
	}
	checkoutURL, err := manager.CreateCheckout(context.Background(), "learner", "checkout-key")
	if err != nil || checkoutURL != gateway.checkoutURL {
		t.Fatalf("CreateCheckout() = %q, %v", checkoutURL, err)
	}
	if gateway.checkoutRequest.Username != "learner" || gateway.checkoutRequest.PriceID != "price_introductory" ||
		gateway.checkoutRequest.IdempotencyKey != "checkout-key" || !strings.Contains(gateway.checkoutRequest.SuccessURL, "checkout=success") {
		t.Fatalf("checkout request = %+v", gateway.checkoutRequest)
	}

	now := time.Now().UTC().Truncate(time.Second)
	gateway.webhook = billingWebhookEvent{
		ID: "evt_checkout", Type: "checkout.session.completed", CreatedAt: now, Livemode: false,
		Username: "learner", CustomerID: "cus_learner", SubscriptionID: "sub_learner", PaymentStatus: "paid",
	}
	applied, err := manager.ProcessWebhook(nil, "signature", now)
	if err != nil || !applied {
		t.Fatalf("ProcessWebhook(checkout) = %t, %v", applied, err)
	}
	applied, err = manager.ProcessWebhook(nil, "signature", now)
	if err != nil || applied {
		t.Fatalf("duplicate ProcessWebhook() = %t, %v", applied, err)
	}
	status, err = manager.Status("learner")
	if err != nil || status.AccessGranted || status.SubscriptionStatus != BillingStatusUnpaid {
		t.Fatalf("Checkout event granted access without a verified Price: %+v, %v", status, err)
	}

	gateway.webhook = billingWebhookEvent{
		ID: "evt_subscription", Type: "customer.subscription.created", CreatedAt: now.Add(time.Second), Livemode: false,
		Username: "learner", CustomerID: "cus_learner", SubscriptionID: "sub_learner",
		SubscriptionStatus: BillingStatusActive,
		SubscriptionItems:  []billingSubscriptionItem{{PriceID: "price_introductory", CurrentPeriodEnd: now.Add(30 * 24 * time.Hour)}},
	}
	applied, err = manager.ProcessWebhook(nil, "signature", now.Add(time.Second))
	if err != nil || !applied {
		t.Fatalf("ProcessWebhook(subscription) = %t, %v", applied, err)
	}
	status, err = manager.Status("learner")
	if err != nil || !status.AccessGranted || !status.CanManage || status.CanCheckout {
		t.Fatalf("verified subscription billing status = %+v, %v", status, err)
	}
	portalURL, err := manager.CreatePortal(context.Background(), "learner", "portal-key")
	if err != nil || portalURL != gateway.portalURL || gateway.portalRequest.CustomerID != "cus_learner" {
		t.Fatalf("CreatePortal() = %q, request=%+v, error=%v", portalURL, gateway.portalRequest, err)
	}

	periodEnd := now.Add(31 * 24 * time.Hour)
	gateway.webhook = billingWebhookEvent{
		ID: "evt_past_due", Type: "customer.subscription.updated", CreatedAt: now.Add(2 * time.Second), Livemode: false,
		Username: "learner", CustomerID: "cus_learner", SubscriptionID: "sub_learner",
		SubscriptionStatus: BillingStatusPastDue,
		SubscriptionItems:  []billingSubscriptionItem{{PriceID: "price_introductory", CurrentPeriodEnd: periodEnd}},
	}
	if _, err := manager.ProcessWebhook(nil, "signature", now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	status, err = manager.Status("learner")
	if err != nil || status.AccessGranted || !status.CanManage || status.SubscriptionStatus != BillingStatusPastDue || status.CurrentPeriodEnd == "" {
		t.Fatalf("past-due billing status = %+v, %v", status, err)
	}
	if _, err := manager.CreateCheckout(context.Background(), "learner", "duplicate-key"); !errors.Is(err, ErrBillingCheckoutUnavailable) {
		t.Fatalf("past-due checkout error = %v", err)
	}
}

func TestUnrelatedStripePriceCannotGrantAccess(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	sessions := NewSessionAuthenticator(store, false)
	if _, err := sessions.RegisterLearner(service, "learner", clientPasswordHashForTest("password")); err != nil {
		t.Fatal(err)
	}
	gateway := &stubBillingGateway{price: validTestBillingPrice()}
	manager := newTestBillingManager(t, store, gateway)
	now := time.Now().UTC()
	gateway.webhook = billingWebhookEvent{
		ID: "evt_other_price", Type: "customer.subscription.created", CreatedAt: now, Livemode: false,
		Username: "learner", CustomerID: "cus_other", SubscriptionID: "sub_other", SubscriptionStatus: BillingStatusActive,
		SubscriptionItems: []billingSubscriptionItem{{PriceID: "price_other"}},
	}
	if _, err := manager.ProcessWebhook(nil, "signature", now); err != nil {
		t.Fatal(err)
	}
	status, err := manager.Status("learner")
	if err != nil || status.AccessGranted || status.SubscriptionStatus != BillingStatusActive || !status.CanManage {
		t.Fatalf("unrelated-price status = %+v, %v", status, err)
	}
}

func TestOutOfOrderPriceEventsRemainFailClosed(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	sessions := NewSessionAuthenticator(store, false)
	if _, err := sessions.RegisterLearner(service, "learner", clientPasswordHashForTest("password")); err != nil {
		t.Fatal(err)
	}
	gateway := &stubBillingGateway{price: validTestBillingPrice()}
	manager := newTestBillingManager(t, store, gateway)
	now := time.Now().UTC()
	gateway.webhook = billingWebhookEvent{
		ID: "evt_newer_wrong_price", Type: "customer.subscription.updated", CreatedAt: now.Add(time.Second), Livemode: false,
		Username: "learner", CustomerID: "cus_learner", SubscriptionID: "sub_learner",
		SubscriptionStatus: BillingStatusActive,
		SubscriptionItems:  []billingSubscriptionItem{{PriceID: "price_other"}},
	}
	if _, err := manager.ProcessWebhook(nil, "signature", now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	gateway.webhook = billingWebhookEvent{
		ID: "evt_older_correct_price", Type: "customer.subscription.created", CreatedAt: now, Livemode: false,
		Username: "learner", CustomerID: "cus_learner", SubscriptionID: "sub_learner",
		SubscriptionStatus: BillingStatusActive,
		SubscriptionItems:  []billingSubscriptionItem{{PriceID: "price_introductory"}},
	}
	if _, err := manager.ProcessWebhook(nil, "signature", now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	status, err := manager.Status("learner")
	if err != nil || status.AccessGranted || status.SubscriptionStatus != BillingStatusActive {
		t.Fatalf("out-of-order billing status = %+v, %v", status, err)
	}
}

func TestKnownSubscriptionLosesAccessWhenConfiguredPriceIsRemoved(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	sessions := NewSessionAuthenticator(store, false)
	if _, err := sessions.RegisterLearner(service, "learner", clientPasswordHashForTest("password")); err != nil {
		t.Fatal(err)
	}
	gateway := &stubBillingGateway{price: validTestBillingPrice()}
	manager := newTestBillingManager(t, store, gateway)
	now := time.Now().UTC()
	gateway.webhook = billingWebhookEvent{
		ID: "evt_correct_price", Type: "customer.subscription.created", CreatedAt: now, Livemode: false,
		Username: "learner", CustomerID: "cus_learner", SubscriptionID: "sub_learner",
		SubscriptionStatus: BillingStatusActive,
		SubscriptionItems:  []billingSubscriptionItem{{PriceID: "price_introductory"}},
	}
	if _, err := manager.ProcessWebhook(nil, "signature", now); err != nil {
		t.Fatal(err)
	}
	status, err := manager.Status("learner")
	if err != nil || !status.AccessGranted {
		t.Fatalf("initial billing status = %+v, %v", status, err)
	}

	gateway.webhook = billingWebhookEvent{
		ID: "evt_unrelated_subscription", Type: "customer.subscription.updated", CreatedAt: now.Add(time.Second), Livemode: false,
		Username: "learner", CustomerID: "cus_other", SubscriptionID: "sub_other", SubscriptionStatus: BillingStatusActive,
		SubscriptionItems: []billingSubscriptionItem{{PriceID: "price_other"}},
	}
	if _, err := manager.ProcessWebhook(nil, "signature", now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	status, err = manager.Status("learner")
	if err != nil || !status.AccessGranted {
		t.Fatalf("unrelated subscription replaced access = %+v, %v", status, err)
	}

	gateway.webhook = billingWebhookEvent{
		ID: "evt_price_changed", Type: "customer.subscription.updated", CreatedAt: now.Add(2 * time.Second), Livemode: false,
		CustomerID: "cus_learner", SubscriptionID: "sub_learner", SubscriptionStatus: BillingStatusActive,
		SubscriptionItems: []billingSubscriptionItem{{PriceID: "price_other"}},
	}
	if _, err := manager.ProcessWebhook(nil, "signature", now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	status, err = manager.Status("learner")
	if err != nil || status.AccessGranted || status.SubscriptionStatus != BillingStatusActive || !status.CanManage {
		t.Fatalf("changed-Price billing status = %+v, %v", status, err)
	}
}

func TestTrialingSubscriptionDoesNotSatisfyPaidAccessGate(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	sessions := NewSessionAuthenticator(store, false)
	if _, err := sessions.RegisterLearner(service, "learner", clientPasswordHashForTest("password")); err != nil {
		t.Fatal(err)
	}
	gateway := &stubBillingGateway{price: validTestBillingPrice()}
	manager := newTestBillingManager(t, store, gateway)
	now := time.Now().UTC()
	gateway.webhook = billingWebhookEvent{
		ID: "evt_trialing", Type: "customer.subscription.created", CreatedAt: now, Livemode: false,
		Username: "learner", CustomerID: "cus_trialing", SubscriptionID: "sub_trialing",
		SubscriptionStatus: BillingStatusTrialing,
		SubscriptionItems:  []billingSubscriptionItem{{PriceID: "price_introductory"}},
	}
	if _, err := manager.ProcessWebhook(nil, "signature", now); err != nil {
		t.Fatal(err)
	}
	status, err := manager.Status("learner")
	if err != nil || status.AccessGranted || status.SubscriptionStatus != BillingStatusTrialing {
		t.Fatalf("trialing billing status = %+v, %v", status, err)
	}
}

func TestStripeGatewayVerifiesAndNormalizesSignedWebhook(t *testing.T) {
	payload := []byte(`{
		"id":"evt_signed","object":"event","type":"checkout.session.completed","created":1786500000,"livemode":false,
		"data":{"object":{"client_reference_id":"learner","customer":"cus_123","subscription":"sub_123",
		"payment_status":"paid","metadata":{"aris_study_username":"learner"}}}
	}`)
	signed := stripe.GenerateTestSignedPayload(&stripe.UnsignedPayload{
		Payload: payload, Secret: "whsec_test", Timestamp: time.Now(),
	})
	gateway := &stripeBillingGateway{}
	event, err := gateway.ParseWebhook(payload, signed.Header, signed.Secret)
	if err != nil {
		t.Fatal(err)
	}
	if event.ID != "evt_signed" || event.Username != "learner" || event.CustomerID != "cus_123" ||
		event.SubscriptionID != "sub_123" || event.PaymentStatus != "paid" {
		t.Fatalf("normalized Stripe event = %+v", event)
	}
	if _, err := gateway.ParseWebhook(payload, "t=1,v1=bad", signed.Secret); err == nil {
		t.Fatal("invalid Stripe signature was accepted")
	}
}

func TestStripeGatewayNormalizesSubscriptionPriceAndPeriod(t *testing.T) {
	payload := []byte(`{
		"id":"evt_subscription","object":"event","type":"customer.subscription.updated","created":1786500000,"livemode":false,
		"data":{"object":{"id":"sub_123","customer":{"id":"cus_123"},"status":"active","cancel_at_period_end":true,
		"metadata":{"aris_study_username":"learner"},"items":{"data":[{"price":{"id":"price_introductory"},"current_period_end":1789000000}]}}}
	}`)
	signed := stripe.GenerateTestSignedPayload(&stripe.UnsignedPayload{
		Payload: payload, Secret: "whsec_test", Timestamp: time.Now(),
	})
	event, err := (&stripeBillingGateway{}).ParseWebhook(payload, signed.Header, signed.Secret)
	if err != nil {
		t.Fatal(err)
	}
	if event.Username != "learner" || event.CustomerID != "cus_123" || event.SubscriptionID != "sub_123" ||
		event.SubscriptionStatus != BillingStatusActive || !event.CancelAtPeriodEnd || len(event.SubscriptionItems) != 1 ||
		event.SubscriptionItems[0].PriceID != "price_introductory" || event.SubscriptionItems[0].CurrentPeriodEnd.IsZero() {
		t.Fatalf("normalized Stripe subscription event = %+v", event)
	}
}

func TestPublicRegistrationCreatesSessionButPaywallProtectsCourseContent(t *testing.T) {
	store := newTestStore(t)
	service := NewService(store, stubPlanner{})
	sessions := NewSessionAuthenticator(store, false)
	service.Sessions = sessions
	service.Authenticator = CompositeAuthenticator{sessions, testAuthenticator(t)}
	gateway := &stubBillingGateway{
		price: validTestBillingPrice(), checkoutURL: "https://checkout.stripe.test/session",
	}
	service.Billing = newTestBillingManager(t, store, gateway)
	handler := NewHTTPHandler(service)

	unauthenticatedCatalog := httptest.NewRecorder()
	handler.ServeHTTP(unauthenticatedCatalog, httptest.NewRequest(http.MethodGet, "/catalog", nil))
	if unauthenticatedCatalog.Code != http.StatusUnauthorized {
		t.Fatalf("public catalog status = %d, want %d", unauthenticatedCatalog.Code, http.StatusUnauthorized)
	}

	registration := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(`{
		"username":"new-learner","password_hash":"`+clientPasswordHashForTest("a long public password")+`"
	}`))
	request.Host = "learn.example.test"
	request.RemoteAddr = "192.0.2.10:1234"
	request.Header.Set("Origin", "http://learn.example.test")
	handler.ServeHTTP(registration, request)
	if registration.Code != http.StatusCreated || !strings.Contains(registration.Body.String(), `"access_granted":false`) {
		t.Fatalf("public registration = %d %s", registration.Code, registration.Body.String())
	}
	var sessionCookie *http.Cookie
	for _, cookie := range registration.Result().Cookies() {
		if cookie.Name == SessionCookieName {
			sessionCookie = cookie
		}
	}
	if sessionCookie == nil {
		t.Fatal("public registration did not create a browser session")
	}

	paidContent := httptest.NewRecorder()
	paidContentRequest := httptest.NewRequest(http.MethodGet, "/catalog", nil)
	paidContentRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(paidContent, paidContentRequest)
	if paidContent.Code != http.StatusPaymentRequired || !strings.Contains(paidContent.Body.String(), `"code":"subscription_required"`) {
		t.Fatalf("unpaid catalog = %d %s", paidContent.Code, paidContent.Body.String())
	}

	status := httptest.NewRecorder()
	statusRequest := httptest.NewRequest(http.MethodGet, "/billing/status", nil)
	statusRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(status, statusRequest)
	if status.Code != http.StatusOK || !strings.Contains(status.Body.String(), `"can_checkout":true`) {
		t.Fatalf("billing status = %d %s", status.Code, status.Body.String())
	}

	checkout := httptest.NewRecorder()
	checkoutRequest := httptest.NewRequest(http.MethodPost, "/billing/checkout", nil)
	checkoutRequest.Host = "learn.example.test"
	checkoutRequest.Header.Set("Origin", "http://learn.example.test")
	checkoutRequest.Header.Set("Idempotency-Key", "start-checkout")
	checkoutRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(checkout, checkoutRequest)
	if checkout.Code != http.StatusCreated || !strings.Contains(checkout.Body.String(), "checkout.stripe.test") {
		t.Fatalf("billing checkout = %d %s", checkout.Code, checkout.Body.String())
	}

	gateway.checkoutErr = errors.New("provider detail that must remain server-side")
	failedCheckout := httptest.NewRecorder()
	failedCheckoutRequest := httptest.NewRequest(http.MethodPost, "/billing/checkout", nil)
	failedCheckoutRequest.Host = "learn.example.test"
	failedCheckoutRequest.Header.Set("Origin", "http://learn.example.test")
	failedCheckoutRequest.Header.Set("Idempotency-Key", "failed-checkout")
	failedCheckoutRequest.AddCookie(sessionCookie)
	handler.ServeHTTP(failedCheckout, failedCheckoutRequest)
	if failedCheckout.Code != http.StatusBadGateway || strings.Contains(failedCheckout.Body.String(), "provider detail") ||
		!strings.Contains(failedCheckout.Body.String(), `"code":"upstream_error"`) {
		t.Fatalf("failed billing checkout = %d %s", failedCheckout.Code, failedCheckout.Body.String())
	}

	adminCatalog := httptest.NewRecorder()
	handler.ServeHTTP(adminCatalog, authenticatedRequest(http.MethodGet, "/catalog", nil, testSystemToken, ""))
	if adminCatalog.Code != http.StatusOK {
		t.Fatalf("operational admin catalog = %d %s", adminCatalog.Code, adminCatalog.Body.String())
	}
}
