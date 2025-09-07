package services

import (
	"fmt"
	"strings"
	
	"twitter-sync/internal/database"
	
	"github.com/sirupsen/logrus"
)

// PaymentProviderFactory manages multiple payment providers
type PaymentProviderFactory struct {
	config    *PaymentProviderConfig
	providers map[string]PaymentProvider
	logger    *logrus.Logger
}

// NewPaymentProviderFactory creates a new payment provider factory
func NewPaymentProviderFactory(config *PaymentProviderConfig, db *database.Database) *PaymentProviderFactory {
	factory := &PaymentProviderFactory{
		config:    config,
		providers: make(map[string]PaymentProvider),
		logger:    logrus.New(),
	}
	
	// Initialize Stripe if configured
	if config.Stripe != nil && config.Stripe.Enabled {
		stripeService := NewStripeService(config.Stripe.SecretKey, config.Stripe.WebhookSecret, db)
		factory.providers["stripe"] = stripeService
		factory.logger.Info("Stripe payment provider initialized")
	}
	
	// Initialize Razorpay if configured
	if config.Razorpay != nil && config.Razorpay.Enabled {
		razorpayService := NewRazorpayService(config.Razorpay.KeyID, config.Razorpay.KeySecret, config.Razorpay.WebhookSecret, db)
		factory.providers["razorpay"] = razorpayService
		factory.logger.Info("Razorpay payment provider initialized")
	}
	
	return factory
}

// GetProvider returns the payment provider by name
func (f *PaymentProviderFactory) GetProvider(providerName string) (PaymentProvider, error) {
	provider, exists := f.providers[strings.ToLower(providerName)]
	if !exists {
		return nil, fmt.Errorf("payment provider '%s' not found or not enabled", providerName)
	}
	return provider, nil
}

// GetPreferredProviderForUser determines the best payment provider for a user
func (f *PaymentProviderFactory) GetPreferredProviderForUser(userCountry, currency string) (PaymentProvider, error) {
	providerName := GetPreferredProvider(f.config, userCountry, currency)
	return f.GetProvider(providerName)
}

// GetDefaultProvider returns the default payment provider
func (f *PaymentProviderFactory) GetDefaultProvider() (PaymentProvider, error) {
	return f.GetProvider(f.config.DefaultProvider)
}

// ListAvailableProviders returns a list of all available providers
func (f *PaymentProviderFactory) ListAvailableProviders() []string {
	providers := make([]string, 0, len(f.providers))
	for name := range f.providers {
		providers = append(providers, name)
	}
	return providers
}

// GetProviderCapabilities returns information about each provider's capabilities
func (f *PaymentProviderFactory) GetProviderCapabilities() map[string]ProviderCapabilities {
	capabilities := make(map[string]ProviderCapabilities)
	
	for name, provider := range f.providers {
		capabilities[name] = ProviderCapabilities{
			Name:                name,
			SupportedCurrencies: provider.GetSupportedCurrencies(),
			DisplayName:         getProviderDisplayName(name),
			Description:         getProviderDescription(name),
			LogoURL:             getProviderLogoURL(name),
		}
	}
	
	return capabilities
}

// ProviderCapabilities describes what a payment provider supports
type ProviderCapabilities struct {
	Name                string   `json:"name"`
	DisplayName         string   `json:"display_name"`
	Description         string   `json:"description"`
	SupportedCurrencies []string `json:"supported_currencies"`
	LogoURL             string   `json:"logo_url"`
}

// CreateCheckoutForUser creates a checkout session using the most appropriate provider
func (f *PaymentProviderFactory) CreateCheckoutForUser(userID uint, planID, successURL, cancelURL, userCountry, currency string) (*CheckoutResponse, error) {
	provider, err := f.GetPreferredProviderForUser(userCountry, currency)
	if err != nil {
		// Fallback to default provider
		provider, err = f.GetDefaultProvider()
		if err != nil {
			return nil, fmt.Errorf("no payment provider available: %w", err)
		}
	}
	
	f.logger.WithFields(logrus.Fields{
		"user_id":      userID,
		"plan_id":      planID,
		"provider":     provider.GetProviderName(),
		"user_country": userCountry,
		"currency":     currency,
	}).Info("Creating checkout session")
	
	return provider.CreateCheckoutSession(userID, planID, successURL, cancelURL)
}

// HandleWebhookForProvider routes webhook to the appropriate provider
func (f *PaymentProviderFactory) HandleWebhookForProvider(providerName string, payload []byte, signature string) error {
	provider, err := f.GetProvider(providerName)
	if err != nil {
		return fmt.Errorf("failed to get provider for webhook: %w", err)
	}
	
	f.logger.WithField("provider", providerName).Info("Handling webhook")
	return provider.HandleWebhook(payload, signature)
}

// Utility functions for provider metadata

func getProviderDisplayName(name string) string {
	switch name {
	case "stripe":
		return "Stripe"
	case "razorpay":
		return "Razorpay"
	default:
		return strings.Title(name)
	}
}

func getProviderDescription(name string) string {
	switch name {
	case "stripe":
		return "Global payments with credit cards and digital wallets"
	case "razorpay":
		return "UPI, cards, wallets, and net banking for India"
	default:
		return "Payment processing"
	}
}

func getProviderLogoURL(name string) string {
	switch name {
	case "stripe":
		return "/images/stripe-logo.png"
	case "razorpay":
		return "/images/razorpay-logo.png"
	default:
		return ""
	}
}

// Multi-provider pricing plans
func GetMultiProviderPricingPlans() []PricingPlan {
	return []PricingPlan{
		{
			ID:          "free",
			Name:        "Free",
			Description: "Perfect for getting started with blocklist management",
			Features: []string{
				"Connect up to 2 Twitter accounts",
				"Daily blocklist synchronization",
				"10 blocks per month (unblocks free)",
				"Basic support",
			},
			Pricing: map[string]Price{
				"USD": {Amount: 0, Currency: "USD", Interval: "month", StripeID: "", RazorpayID: ""},
				"INR": {Amount: 0, Currency: "INR", Interval: "month", StripeID: "", RazorpayID: ""},
			},
			Limits: PlanLimits{
				ConnectedAccounts: 2,
				SyncFrequency:     1440, // 24 hours
				MonthlyBlocks:     10,
			},
		},
		{
			ID:          "pro",
			Name:        "Pro",
			Description: "For active users who need frequent synchronization",
			Features: []string{
				"Connect up to 50 Twitter accounts",
				"Hourly blocklist synchronization",
				"5,000 blocks per month (unblocks free)",
				"Priority email support",
				"Advanced sync settings",
			},
			Pricing: map[string]Price{
				"USD": {Amount: 1999, Currency: "USD", Interval: "month", StripeID: "price_pro_monthly", RazorpayID: "plan_pro_usd"},
				"INR": {Amount: 149900, Currency: "INR", Interval: "month", StripeID: "", RazorpayID: "plan_pro_inr"}, // ₹1,499
			},
			Limits: PlanLimits{
				ConnectedAccounts: 50,
				SyncFrequency:     60, // 1 hour
				MonthlyBlocks:     5000,
			},
		},
		{
			ID:          "enterprise",
			Name:        "Enterprise",
			Description: "For organizations with extensive moderation needs",
			Features: []string{
				"Unlimited Twitter accounts",
				"Real-time blocklist synchronization",
				"50,000 blocks per month (unblocks free)",
				"Priority phone + email support",
				"Custom sync rules and filters",
				"API access for integrations",
				"Advanced analytics dashboard",
			},
			Pricing: map[string]Price{
				"USD": {Amount: 9999, Currency: "USD", Interval: "month", StripeID: "price_enterprise_monthly", RazorpayID: "plan_enterprise_usd"},
				"INR": {Amount: 799900, Currency: "INR", Interval: "month", StripeID: "", RazorpayID: "plan_enterprise_inr"}, // ₹7,999
			},
			Limits: PlanLimits{
				ConnectedAccounts: -1, // Unlimited
				SyncFrequency:     5,  // 5 minutes
				MonthlyBlocks:     50000,
			},
		},
	}
}

// GetPlanForUser returns the appropriate pricing plan for a user's currency/location
func GetPlanForUser(planID, currency, userCountry string) (*PricingPlan, *Price, error) {
	plans := GetMultiProviderPricingPlans()
	
	for _, plan := range plans {
		if plan.ID == planID {
			// Prefer user's currency, fallback to USD
			if price, exists := plan.Pricing[currency]; exists {
				return &plan, &price, nil
			}
			if price, exists := plan.Pricing["USD"]; exists {
				return &plan, &price, nil
			}
			return nil, nil, fmt.Errorf("no pricing available for plan %s in currency %s", planID, currency)
		}
	}
	
	return nil, nil, fmt.Errorf("plan %s not found", planID)
}