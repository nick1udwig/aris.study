package arisstudy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v86"
)

type stripeBillingGateway struct {
	client *stripe.Client
}

func newStripeBillingGateway(apiKey string) billingGateway {
	return &stripeBillingGateway{client: stripe.NewClient(apiKey)}
}

func (gateway *stripeBillingGateway) RetrievePrice(ctx context.Context, priceID string) (BillingPrice, error) {
	price, err := gateway.client.V1Prices.Retrieve(ctx, priceID, &stripe.PriceRetrieveParams{})
	if err != nil {
		return BillingPrice{}, err
	}
	result := BillingPrice{
		ID: price.ID, Active: price.Active, Livemode: price.Livemode,
		Currency: string(price.Currency), UnitAmount: price.UnitAmount, Type: string(price.Type),
	}
	if price.Recurring != nil {
		result.Interval = string(price.Recurring.Interval)
		result.IntervalCount = price.Recurring.IntervalCount
	}
	return result, nil
}

func (gateway *stripeBillingGateway) CreateCheckout(ctx context.Context, request billingCheckoutRequest) (string, error) {
	params := &stripe.CheckoutSessionCreateParams{
		SuccessURL: stripe.String(request.SuccessURL), CancelURL: stripe.String(request.CancelURL),
		ClientReferenceID: stripe.String(request.Username), Mode: stripe.String("subscription"),
		PaymentMethodTypes: []*string{stripe.String("card")},
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{{
			Price: stripe.String(request.PriceID), Quantity: stripe.Int64(1),
		}},
		Metadata: map[string]string{billingUsernameMetadataKey: request.Username},
		SubscriptionData: &stripe.CheckoutSessionCreateSubscriptionDataParams{
			Metadata: map[string]string{billingUsernameMetadataKey: request.Username},
		},
	}
	if request.CustomerID != "" {
		params.Customer = stripe.String(request.CustomerID)
	}
	if request.IdempotencyKey != "" {
		params.SetIdempotencyKey(request.IdempotencyKey)
	}
	session, err := gateway.client.V1CheckoutSessions.Create(ctx, params)
	if err != nil {
		return "", err
	}
	if session == nil || strings.TrimSpace(session.URL) == "" {
		return "", errors.New("Stripe Checkout did not return a redirect URL")
	}
	return session.URL, nil
}

func (gateway *stripeBillingGateway) CreatePortal(ctx context.Context, request billingPortalRequest) (string, error) {
	params := &stripe.BillingPortalSessionCreateParams{
		Customer: stripe.String(request.CustomerID), ReturnURL: stripe.String(request.ReturnURL),
	}
	if request.IdempotencyKey != "" {
		params.SetIdempotencyKey(request.IdempotencyKey)
	}
	session, err := gateway.client.V1BillingPortalSessions.Create(ctx, params)
	if err != nil {
		return "", err
	}
	if session == nil || strings.TrimSpace(session.URL) == "" {
		return "", errors.New("Stripe customer portal did not return a redirect URL")
	}
	return session.URL, nil
}

func (gateway *stripeBillingGateway) ParseWebhook(payload []byte, signature, secret string) (billingWebhookEvent, error) {
	stripeEvent, err := stripe.ConstructEvent(payload, signature, secret, stripe.WithIgnoreAPIVersionMismatch())
	if err != nil {
		return billingWebhookEvent{}, fmt.Errorf("verify Stripe webhook: %w", err)
	}
	event := billingWebhookEvent{
		ID: stripeEvent.ID, Type: string(stripeEvent.Type), Livemode: stripeEvent.Livemode,
		CreatedAt: time.Unix(stripeEvent.Created, 0).UTC(),
	}
	switch event.Type {
	case "checkout.session.completed":
		var object stripeCheckoutWebhookObject
		if err := json.Unmarshal(stripeEvent.Data.Raw, &object); err != nil {
			return billingWebhookEvent{}, fmt.Errorf("decode Stripe Checkout webhook: %w", err)
		}
		event.Username = strings.TrimSpace(object.Metadata[billingUsernameMetadataKey])
		if reference := strings.TrimSpace(object.ClientReferenceID); reference != "" && event.Username != "" && reference != event.Username {
			return billingWebhookEvent{}, errors.New("Stripe Checkout account references do not match")
		}
		event.CustomerID = object.Customer.ID
		event.SubscriptionID = object.Subscription.ID
		event.PaymentStatus = object.PaymentStatus
	case "customer.subscription.created", "customer.subscription.updated", "customer.subscription.deleted":
		var object stripeSubscriptionWebhookObject
		if err := json.Unmarshal(stripeEvent.Data.Raw, &object); err != nil {
			return billingWebhookEvent{}, fmt.Errorf("decode Stripe subscription webhook: %w", err)
		}
		event.Username = strings.TrimSpace(object.Metadata[billingUsernameMetadataKey])
		event.CustomerID = object.Customer.ID
		event.SubscriptionID = object.ID
		event.SubscriptionStatus = object.Status
		event.CancelAtPeriodEnd = object.CancelAtPeriodEnd
		for _, item := range object.Items.Data {
			event.SubscriptionItems = append(event.SubscriptionItems, billingSubscriptionItem{
				PriceID: item.Price.ID, CurrentPeriodEnd: unixBillingTime(item.CurrentPeriodEnd),
			})
		}
	}
	return event, nil
}

type stripeExpandableID struct {
	ID string
}

func (value *stripeExpandableID) UnmarshalJSON(data []byte) error {
	var id string
	if err := json.Unmarshal(data, &id); err == nil {
		value.ID = id
		return nil
	}
	var object struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(data, &object); err != nil {
		return err
	}
	value.ID = object.ID
	return nil
}

type stripeCheckoutWebhookObject struct {
	ClientReferenceID string             `json:"client_reference_id"`
	Customer          stripeExpandableID `json:"customer"`
	Subscription      stripeExpandableID `json:"subscription"`
	PaymentStatus     string             `json:"payment_status"`
	Metadata          map[string]string  `json:"metadata"`
}

type stripeSubscriptionWebhookObject struct {
	ID                string             `json:"id"`
	Customer          stripeExpandableID `json:"customer"`
	Status            string             `json:"status"`
	CancelAtPeriodEnd bool               `json:"cancel_at_period_end"`
	Metadata          map[string]string  `json:"metadata"`
	Items             struct {
		Data []struct {
			Price            stripeExpandableID `json:"price"`
			CurrentPeriodEnd int64              `json:"current_period_end"`
		} `json:"data"`
	} `json:"items"`
}

func unixBillingTime(value int64) time.Time {
	if value <= 0 {
		return time.Time{}
	}
	return time.Unix(value, 0).UTC()
}
