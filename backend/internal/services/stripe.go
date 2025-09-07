package services

import (
	"encoding/json"
	"fmt"
	"time"

	"twitter-sync/internal/database"
	"twitter-sync/internal/models"

	"github.com/sirupsen/logrus"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/checkout/session"
	"github.com/stripe/stripe-go/v76/customer"
	"github.com/stripe/stripe-go/v76/webhook"
)

type StripeService struct {
	db            *database.Database
	webhookSecret string
	logger        *logrus.Logger
}

type CheckoutSessionRequest struct {
	PriceID     string `json:"price_id"`
	SuccessURL  string `json:"success_url"`
	CancelURL   string `json:"cancel_url"`
}

func NewStripeService(secretKey, webhookSecret string, db *database.Database) *StripeService {
	stripe.Key = secretKey
	
	return &StripeService{
		db:            db,
		webhookSecret: webhookSecret,
		logger:        logrus.New(),
	}
}

// CreateCheckoutSession creates a Stripe checkout session for a user (legacy method)
func (s *StripeService) CreateCheckoutSessionLegacy(userID uint, priceID, successURL, cancelURL string) (*stripe.CheckoutSession, error) {
	user, err := s.db.GetUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Create or get Stripe customer
	customerID, err := s.ensureCustomer(user)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure customer: %w", err)
	}

	params := &stripe.CheckoutSessionParams{
		Customer: stripe.String(customerID),
		PaymentMethodTypes: stripe.StringSlice([]string{
			"card",
		}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		SuccessURL: stripe.String(successURL),
		CancelURL:  stripe.String(cancelURL),
		Metadata: map[string]string{
			"user_id": fmt.Sprintf("%d", userID),
		},
	}

	session, err := session.New(params)
	if err != nil {
		return nil, fmt.Errorf("failed to create checkout session: %w", err)
	}

	return session, nil
}

// PaymentProvider interface implementation

// CreateCheckoutSession implements PaymentProvider interface
func (s *StripeService) CreateCheckoutSession(userID uint, planID, successURL, cancelURL string) (*CheckoutResponse, error) {
	session, err := s.CreateCheckoutSessionLegacy(userID, planID, successURL, cancelURL)
	if err != nil {
		return nil, err
	}
	
	return &CheckoutResponse{
		SessionID:   session.ID,
		CheckoutURL: session.URL,
		Metadata: map[string]string{
			"user_id": fmt.Sprintf("%d", userID),
			"plan_id": planID,
		},
		Provider: "stripe",
	}, nil
}

// GetProviderName implements PaymentProvider interface
func (s *StripeService) GetProviderName() string {
	return "stripe"
}

// GetSupportedCurrencies implements PaymentProvider interface
func (s *StripeService) GetSupportedCurrencies() []string {
	return []string{"USD", "EUR", "GBP", "CAD", "AUD", "JPY", "INR", "SGD", "CHF", "NOK", "SEK", "DKK"}
}

// ValidateWebhookSignature implements PaymentProvider interface
func (s *StripeService) ValidateWebhookSignature(payload []byte, signature string) error {
	_, err := webhook.ConstructEvent(payload, signature, s.webhookSecret)
	return err
}

// ensureCustomer creates a Stripe customer if one doesn't exist
func (s *StripeService) ensureCustomer(user *models.User) (string, error) {
	if user.StripeCustomerID != "" {
		return user.StripeCustomerID, nil
	}

	params := &stripe.CustomerParams{
		Email: stripe.String(user.Email),
		Name:  stripe.String(fmt.Sprintf("%s %s", user.FirstName, user.LastName)),
		Metadata: map[string]string{
			"user_id": fmt.Sprintf("%d", user.ID),
		},
	}

	customer, err := customer.New(params)
	if err != nil {
		return "", fmt.Errorf("failed to create customer: %w", err)
	}

	// Update user with customer ID
	user.StripeCustomerID = customer.ID
	if err := s.db.UpdateUser(user); err != nil {
		s.logger.WithError(err).Error("Failed to update user with Stripe customer ID")
	}

	return customer.ID, nil
}

// HandleWebhook processes Stripe webhook events
func (s *StripeService) HandleWebhook(payload []byte, signature string) error {
	event, err := webhook.ConstructEvent(payload, signature, s.webhookSecret)
	if err != nil {
		return fmt.Errorf("failed to verify webhook signature: %w", err)
	}

	s.logger.WithField("event_type", event.Type).Info("Processing Stripe webhook")

	switch event.Type {
	case "checkout.session.completed":
		data, _ := json.Marshal(event.Data.Object)
		return s.handleCheckoutSessionCompleted(data)
	case "invoice.payment_succeeded":
		data, _ := json.Marshal(event.Data.Object)
		return s.handleInvoicePaymentSucceeded(data)
	case "invoice.payment_failed":
		data, _ := json.Marshal(event.Data.Object)
		return s.handleInvoicePaymentFailed(data)
	case "customer.subscription.updated":
		data, _ := json.Marshal(event.Data.Object)
		return s.handleSubscriptionUpdated(data)
	case "customer.subscription.deleted":
		data, _ := json.Marshal(event.Data.Object)
		return s.handleSubscriptionDeleted(data)
	default:
		s.logger.WithField("event_type", event.Type).Info("Unhandled webhook event")
	}

	return nil
}

func (s *StripeService) handleCheckoutSessionCompleted(data json.RawMessage) error {
	var session stripe.CheckoutSession
	if err := json.Unmarshal(data, &session); err != nil {
		return fmt.Errorf("failed to parse session: %w", err)
	}

	userIDStr, exists := session.Metadata["user_id"]
	if !exists {
		return fmt.Errorf("user_id not found in session metadata")
	}

	var userID uint
	if _, err := fmt.Sscanf(userIDStr, "%d", &userID); err != nil {
		return fmt.Errorf("invalid user_id in metadata: %w", err)
	}

	user, err := s.db.GetUserByID(userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	// Update user subscription
	user.SubscriptionID = session.Subscription.ID
	user.SubscriptionStatus = "active"
	
	// Set subscription tier based on price
	// This would be determined by the price_id in a real implementation
	user.SubscriptionTier = models.TierPro
	user.ConnectedAccountsLimit = 50 // Pro tier limit
	user.SyncFrequencyMinutes = 60   // 1 hour for pro tier
	user.MonthlyBlockLimit = 5000    // 5k blocks per month for pro tier

	if err := s.db.UpdateUser(user); err != nil {
		return fmt.Errorf("failed to update user subscription: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"user_id": userID,
		"subscription_id": session.Subscription.ID,
	}).Info("Subscription activated")

	return nil
}

func (s *StripeService) handleInvoicePaymentSucceeded(data json.RawMessage) error {
	var invoice stripe.Invoice
	if err := json.Unmarshal(data, &invoice); err != nil {
		return fmt.Errorf("failed to parse invoice: %w", err)
	}

	// Find user by customer ID
	user, err := s.getUserByCustomerID(invoice.Customer.ID)
	if err != nil {
		return fmt.Errorf("failed to get user by customer ID: %w", err)
	}

	// Update subscription status
	user.SubscriptionStatus = "active"
	// Set next billing cycle end date
	if invoice.PeriodEnd > 0 {
		endDate := time.Unix(invoice.PeriodEnd, 0)
		user.SubscriptionEndsAt = &endDate
	}

	if err := s.db.UpdateUser(user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (s *StripeService) handleInvoicePaymentFailed(data json.RawMessage) error {
	var invoice stripe.Invoice
	if err := json.Unmarshal(data, &invoice); err != nil {
		return fmt.Errorf("failed to parse invoice: %w", err)
	}

	user, err := s.getUserByCustomerID(invoice.Customer.ID)
	if err != nil {
		return fmt.Errorf("failed to get user by customer ID: %w", err)
	}

	// Mark subscription as past due
	user.SubscriptionStatus = "past_due"

	if err := s.db.UpdateUser(user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (s *StripeService) handleSubscriptionUpdated(data json.RawMessage) error {
	var subscription stripe.Subscription
	if err := json.Unmarshal(data, &subscription); err != nil {
		return fmt.Errorf("failed to parse subscription: %w", err)
	}

	user, err := s.getUserByCustomerID(subscription.Customer.ID)
	if err != nil {
		return fmt.Errorf("failed to get user by customer ID: %w", err)
	}

	// Update subscription status
	user.SubscriptionStatus = string(subscription.Status)
	
	// Update subscription end date
	if subscription.CurrentPeriodEnd > 0 {
		endDate := time.Unix(subscription.CurrentPeriodEnd, 0)
		user.SubscriptionEndsAt = &endDate
	}

	if err := s.db.UpdateUser(user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (s *StripeService) handleSubscriptionDeleted(data json.RawMessage) error {
	var subscription stripe.Subscription
	if err := json.Unmarshal(data, &subscription); err != nil {
		return fmt.Errorf("failed to parse subscription: %w", err)
	}

	user, err := s.getUserByCustomerID(subscription.Customer.ID)
	if err != nil {
		return fmt.Errorf("failed to get user by customer ID: %w", err)
	}

	// Downgrade to free tier
	user.SubscriptionTier = models.TierFree
	user.SubscriptionStatus = "canceled"
	user.ConnectedAccountsLimit = 2
	user.SyncFrequencyMinutes = 1440 // 24 hours
	user.MonthlyBlockLimit = 10      // 10 blocks per month for free tier

	if err := s.db.UpdateUser(user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	s.logger.WithField("user_id", user.ID).Info("Subscription canceled, downgraded to free tier")

	return nil
}

func (s *StripeService) getUserByCustomerID(customerID string) (*models.User, error) {
	var user models.User
	err := s.db.DB.Where("stripe_customer_id = ?", customerID).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}