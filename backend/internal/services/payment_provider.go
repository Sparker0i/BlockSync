package services

import (
	"twitter-sync/internal/models"
)

// PaymentProvider defines the interface that all payment providers must implement
type PaymentProvider interface {
	// CreateCheckoutSession creates a checkout session for a subscription
	CreateCheckoutSession(userID uint, planID, successURL, cancelURL string) (*CheckoutResponse, error)
	
	// HandleWebhook processes webhook events from the payment provider
	HandleWebhook(payload []byte, signature string) error
	
	// GetProviderName returns the name of the payment provider
	GetProviderName() string
	
	// GetSupportedCurrencies returns the list of supported currencies
	GetSupportedCurrencies() []string
	
	// ValidateWebhookSignature validates the webhook signature
	ValidateWebhookSignature(payload []byte, signature string) error
}

// CheckoutResponse represents a standardized checkout session response
type CheckoutResponse struct {
	SessionID   string            `json:"session_id"`
	CheckoutURL string            `json:"checkout_url"`
	Metadata    map[string]string `json:"metadata"`
	Provider    string            `json:"provider"`
}

// SubscriptionEvent represents a standardized subscription event from any provider
type SubscriptionEvent struct {
	Type           string                 `json:"type"`
	UserID         uint                   `json:"user_id"`
	SubscriptionID string                 `json:"subscription_id"`
	CustomerID     string                 `json:"customer_id"`
	PlanID         string                 `json:"plan_id"`
	Status         string                 `json:"status"`
	Amount         int64                  `json:"amount"`
	Currency       string                 `json:"currency"`
	Provider       string                 `json:"provider"`
	Metadata       map[string]interface{} `json:"metadata"`
}

// PaymentProviderConfig holds configuration for payment providers
type PaymentProviderConfig struct {
	DefaultProvider string
	Stripe          *StripeConfig
	Razorpay        *RazorpayConfig
}

type StripeConfig struct {
	SecretKey     string
	WebhookSecret string
	Enabled       bool
}

type RazorpayConfig struct {
	KeyID         string
	KeySecret     string
	WebhookSecret string
	Enabled       bool
}

// GetPreferredProvider determines which payment provider to use based on user location/currency
func GetPreferredProvider(config *PaymentProviderConfig, userCountry, currency string) string {
	// India-specific logic
	if userCountry == "IN" || currency == "INR" {
		if config.Razorpay != nil && config.Razorpay.Enabled {
			return "razorpay"
		}
	}
	
	// Default to Stripe for global customers
	if config.Stripe != nil && config.Stripe.Enabled {
		return "stripe"
	}
	
	// Fallback to default provider
	return config.DefaultProvider
}

// PricingPlan represents a pricing plan that can work with multiple providers
type PricingPlan struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Features    []string          `json:"features"`
	Pricing     map[string]Price  `json:"pricing"` // currency -> price
	Limits      PlanLimits        `json:"limits"`
}

type Price struct {
	Amount       int64  `json:"amount"`        // Amount in smallest currency unit
	Currency     string `json:"currency"`      // Currency code (USD, INR)
	Interval     string `json:"interval"`      // month, year
	StripeID     string `json:"stripe_id"`     // Stripe price ID
	RazorpayID   string `json:"razorpay_id"`   // Razorpay plan ID
}

type PlanLimits struct {
	ConnectedAccounts int      `json:"connected_accounts"`
	SyncFrequency     int      `json:"sync_frequency_minutes"`
	MonthlyBlocks     int      `json:"monthly_blocks"`
	Features          []string `json:"features"`
}

// ApplySubscriptionUpdate updates user subscription based on provider event
func ApplySubscriptionUpdate(user *models.User, event *SubscriptionEvent) error {
	switch event.Type {
	case "subscription.created", "subscription.activated":
		return activateSubscription(user, event)
	case "subscription.cancelled", "subscription.expired":
		return cancelSubscription(user, event)
	case "subscription.updated":
		return updateSubscription(user, event)
	case "payment.failed":
		return handlePaymentFailure(user, event)
	}
	return nil
}

func activateSubscription(user *models.User, event *SubscriptionEvent) error {
	// Map plan ID to subscription tier
	tier := mapPlanToTier(event.PlanID)
	
	user.SubscriptionTier = tier
	user.SubscriptionStatus = "active"
	user.SubscriptionID = event.SubscriptionID
	
	// Apply plan limits based on tier
	switch tier {
	case models.TierFree:
		user.ConnectedAccountsLimit = 2
		user.SyncFrequencyMinutes = 1440 // 24 hours
		user.MonthlyBlockLimit = 10
	case models.TierPro:
		user.ConnectedAccountsLimit = 50
		user.SyncFrequencyMinutes = 60 // 1 hour
		user.MonthlyBlockLimit = 5000
	case models.TierEnterprise:
		user.ConnectedAccountsLimit = -1 // Unlimited
		user.SyncFrequencyMinutes = 5    // 5 minutes
		user.MonthlyBlockLimit = 50000
	}
	
	return nil
}

func cancelSubscription(user *models.User, event *SubscriptionEvent) error {
	user.SubscriptionTier = models.TierFree
	user.SubscriptionStatus = "cancelled"
	user.ConnectedAccountsLimit = 2
	user.SyncFrequencyMinutes = 1440
	user.MonthlyBlockLimit = 10
	return nil
}

func updateSubscription(user *models.User, event *SubscriptionEvent) error {
	// Handle subscription updates (plan changes, etc.)
	return activateSubscription(user, event)
}

func handlePaymentFailure(user *models.User, event *SubscriptionEvent) error {
	user.SubscriptionStatus = "past_due"
	return nil
}

func mapPlanToTier(planID string) models.SubscriptionTier {
	switch planID {
	case "free", "plan_free":
		return models.TierFree
	case "pro", "plan_pro", "price_pro_monthly", "plan_pro_inr":
		return models.TierPro
	case "enterprise", "plan_enterprise", "price_enterprise_monthly", "plan_enterprise_inr":
		return models.TierEnterprise
	default:
		return models.TierFree
	}
}