package services

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"twitter-sync/internal/database"
	"twitter-sync/internal/models"

	"github.com/sirupsen/logrus"
)

type RazorpayService struct {
	keyID         string
	keySecret     string
	webhookSecret string
	db            *database.Database
	logger        *logrus.Logger
	baseURL       string
}

// Razorpay API structures
type RazorpaySubscriptionRequest struct {
	PlanID         string                 `json:"plan_id"`
	CustomerNotify int                    `json:"customer_notify"`
	TotalCount     int                    `json:"total_count"`
	Notes          map[string]interface{} `json:"notes"`
	NotifyInfo     NotifyInfo             `json:"notify_info"`
}

type NotifyInfo struct {
	NotifyPhone string `json:"notify_phone,omitempty"`
	NotifyEmail string `json:"notify_email,omitempty"`
}

type RazorpaySubscriptionResponse struct {
	ID             string                 `json:"id"`
	Entity         string                 `json:"entity"`
	PlanID         string                 `json:"plan_id"`
	CustomerID     string                 `json:"customer_id"`
	Status         string                 `json:"status"`
	CurrentStart   int64                  `json:"current_start"`
	CurrentEnd     int64                  `json:"current_end"`
	EndedAt        int64                  `json:"ended_at,omitempty"`
	Quantity       int                    `json:"quantity"`
	Notes          map[string]interface{} `json:"notes"`
	ChargeAt       int64                  `json:"charge_at"`
	StartAt        int64                  `json:"start_at,omitempty"`
	EndAt          int64                  `json:"end_at,omitempty"`
	AuthAttempts   int                    `json:"auth_attempts"`
	TotalCount     int                    `json:"total_count"`
	PaidCount      int                    `json:"paid_count"`
	CustomerNotify bool                   `json:"customer_notify"`
	CreatedAt      int64                  `json:"created_at"`
	ExpireBy       int64                  `json:"expire_by,omitempty"`
	ShortURL       string                 `json:"short_url"`
}

type RazorpayWebhookEvent struct {
	Entity      string      `json:"entity"`
	AccountID   string      `json:"account_id"`
	Event       string      `json:"event"`
	Contains    []string    `json:"contains"`
	Payload     interface{} `json:"payload"`
	CreatedAt   int64       `json:"created_at"`
}

type RazorpayCustomerRequest struct {
	Name    string                 `json:"name"`
	Email   string                 `json:"email"`
	Contact string                 `json:"contact,omitempty"`
	Notes   map[string]interface{} `json:"notes"`
}

type RazorpayCustomerResponse struct {
	ID        string                 `json:"id"`
	Entity    string                 `json:"entity"`
	Name      string                 `json:"name"`
	Email     string                 `json:"email"`
	Contact   string                 `json:"contact"`
	Notes     map[string]interface{} `json:"notes"`
	CreatedAt int64                  `json:"created_at"`
}

func NewRazorpayService(keyID, keySecret, webhookSecret string, db *database.Database) *RazorpayService {
	return &RazorpayService{
		keyID:         keyID,
		keySecret:     keySecret,
		webhookSecret: webhookSecret,
		db:            db,
		logger:        logrus.New(),
		baseURL:       "https://api.razorpay.com/v1",
	}
}

// CreateCheckoutSession implements PaymentProvider interface
func (r *RazorpayService) CreateCheckoutSession(userID uint, planID, successURL, cancelURL string) (*CheckoutResponse, error) {
	user, err := r.db.GetUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Create or get Razorpay customer
	customerID, err := r.ensureCustomer(user)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure customer: %w", err)
	}

	// Create subscription
	subscriptionReq := RazorpaySubscriptionRequest{
		PlanID:         planID,
		CustomerNotify: 1,
		TotalCount:     120, // 10 years worth of monthly billing
		Notes: map[string]interface{}{
			"user_id": strconv.FormatUint(uint64(userID), 10),
		},
		NotifyInfo: NotifyInfo{
			NotifyEmail: user.Email,
		},
	}

	subscription, err := r.createSubscription(subscriptionReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create subscription: %w", err)
	}

	// Update user with subscription details
	user.SubscriptionID = subscription.ID
	if subscription.CustomerID != "" {
		user.StripeCustomerID = subscription.CustomerID // Reuse this field for Razorpay customer ID
	}
	
	if err := r.db.UpdateUser(user); err != nil {
		r.logger.WithError(err).Error("Failed to update user with subscription details")
	}

	return &CheckoutResponse{
		SessionID:   subscription.ID,
		CheckoutURL: subscription.ShortURL,
		Metadata: map[string]string{
			"user_id":    strconv.FormatUint(uint64(userID), 10),
			"plan_id":    planID,
			"customer_id": customerID,
		},
		Provider: "razorpay",
	}, nil
}

// HandleWebhook implements PaymentProvider interface
func (r *RazorpayService) HandleWebhook(payload []byte, signature string) error {
	if err := r.ValidateWebhookSignature(payload, signature); err != nil {
		return fmt.Errorf("invalid webhook signature: %w", err)
	}

	var event RazorpayWebhookEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("failed to parse webhook payload: %w", err)
	}

	r.logger.WithField("event", event.Event).Info("Processing Razorpay webhook")

	switch event.Event {
	case "subscription.activated":
		return r.handleSubscriptionActivated(event)
	case "subscription.charged":
		return r.handleSubscriptionCharged(event)
	case "subscription.completed":
		return r.handleSubscriptionCompleted(event)
	case "subscription.cancelled":
		return r.handleSubscriptionCancelled(event)
	case "subscription.halted":
		return r.handleSubscriptionHalted(event)
	case "payment.failed":
		return r.handlePaymentFailed(event)
	default:
		r.logger.WithField("event", event.Event).Info("Unhandled Razorpay webhook event")
	}

	return nil
}

// GetProviderName implements PaymentProvider interface
func (r *RazorpayService) GetProviderName() string {
	return "razorpay"
}

// GetSupportedCurrencies implements PaymentProvider interface
func (r *RazorpayService) GetSupportedCurrencies() []string {
	return []string{"INR", "USD", "EUR", "GBP", "AUD", "CAD", "SGD"}
}

// ValidateWebhookSignature implements PaymentProvider interface
func (r *RazorpayService) ValidateWebhookSignature(payload []byte, signature string) error {
	expectedSignature := r.generateWebhookSignature(payload)
	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return fmt.Errorf("webhook signature mismatch")
	}
	return nil
}

// Private methods

func (r *RazorpayService) makeRequest(method, endpoint string, body interface{}) (*http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, r.baseURL+endpoint, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(r.keyID, r.keySecret)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	return client.Do(req)
}

func (r *RazorpayService) ensureCustomer(user *models.User) (string, error) {
	// Check if user already has a Razorpay customer ID
	if user.StripeCustomerID != "" && len(user.StripeCustomerID) > 10 {
		// If it starts with 'cust_', it's likely a Razorpay customer ID
		if user.StripeCustomerID[:5] == "cust_" {
			return user.StripeCustomerID, nil
		}
	}

	// Create new customer
	customerReq := RazorpayCustomerRequest{
		Name:  fmt.Sprintf("%s %s", user.FirstName, user.LastName),
		Email: user.Email,
		Notes: map[string]interface{}{
			"user_id": strconv.FormatUint(uint64(user.ID), 10),
		},
	}

	resp, err := r.makeRequest("POST", "/customers", customerReq)
	if err != nil {
		return "", fmt.Errorf("failed to make customer request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to create customer, status: %d, body: %s", resp.StatusCode, string(body))
	}

	var customer RazorpayCustomerResponse
	if err := json.NewDecoder(resp.Body).Decode(&customer); err != nil {
		return "", fmt.Errorf("failed to decode customer response: %w", err)
	}

	// Update user with customer ID
	user.StripeCustomerID = customer.ID // Reuse this field
	if err := r.db.UpdateUser(user); err != nil {
		r.logger.WithError(err).Error("Failed to update user with Razorpay customer ID")
	}

	return customer.ID, nil
}

func (r *RazorpayService) createSubscription(req RazorpaySubscriptionRequest) (*RazorpaySubscriptionResponse, error) {
	resp, err := r.makeRequest("POST", "/subscriptions", req)
	if err != nil {
		return nil, fmt.Errorf("failed to make subscription request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to create subscription, status: %d, body: %s", resp.StatusCode, string(body))
	}

	var subscription RazorpaySubscriptionResponse
	if err := json.NewDecoder(resp.Body).Decode(&subscription); err != nil {
		return nil, fmt.Errorf("failed to decode subscription response: %w", err)
	}

	return &subscription, nil
}

func (r *RazorpayService) generateWebhookSignature(payload []byte) string {
	mac := hmac.New(sha256.New, []byte(r.webhookSecret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// Webhook handlers

func (r *RazorpayService) handleSubscriptionActivated(event RazorpayWebhookEvent) error {
	subscriptionData, err := r.extractSubscriptionFromPayload(event.Payload)
	if err != nil {
		return err
	}

	user, err := r.getUserFromSubscription(subscriptionData)
	if err != nil {
		return err
	}

	// Activate subscription
	subscriptionEvent := &SubscriptionEvent{
		Type:           "subscription.activated",
		UserID:         user.ID,
		SubscriptionID: subscriptionData["id"].(string),
		PlanID:         subscriptionData["plan_id"].(string),
		Status:         "active",
		Provider:       "razorpay",
	}

	if err := ApplySubscriptionUpdate(user, subscriptionEvent); err != nil {
		return fmt.Errorf("failed to apply subscription update: %w", err)
	}

	return r.db.UpdateUser(user)
}

func (r *RazorpayService) handleSubscriptionCharged(event RazorpayWebhookEvent) error {
	// Handle successful payment
	return r.handleSubscriptionActivated(event)
}

func (r *RazorpayService) handleSubscriptionCompleted(event RazorpayWebhookEvent) error {
	subscriptionData, err := r.extractSubscriptionFromPayload(event.Payload)
	if err != nil {
		return err
	}

	user, err := r.getUserFromSubscription(subscriptionData)
	if err != nil {
		return err
	}

	subscriptionEvent := &SubscriptionEvent{
		Type:           "subscription.completed",
		UserID:         user.ID,
		SubscriptionID: subscriptionData["id"].(string),
		Status:         "completed",
		Provider:       "razorpay",
	}

	if err := ApplySubscriptionUpdate(user, subscriptionEvent); err != nil {
		return fmt.Errorf("failed to apply subscription update: %w", err)
	}

	return r.db.UpdateUser(user)
}

func (r *RazorpayService) handleSubscriptionCancelled(event RazorpayWebhookEvent) error {
	subscriptionData, err := r.extractSubscriptionFromPayload(event.Payload)
	if err != nil {
		return err
	}

	user, err := r.getUserFromSubscription(subscriptionData)
	if err != nil {
		return err
	}

	subscriptionEvent := &SubscriptionEvent{
		Type:           "subscription.cancelled",
		UserID:         user.ID,
		SubscriptionID: subscriptionData["id"].(string),
		Status:         "cancelled",
		Provider:       "razorpay",
	}

	if err := ApplySubscriptionUpdate(user, subscriptionEvent); err != nil {
		return fmt.Errorf("failed to apply subscription update: %w", err)
	}

	return r.db.UpdateUser(user)
}

func (r *RazorpayService) handleSubscriptionHalted(event RazorpayWebhookEvent) error {
	return r.handleSubscriptionCancelled(event)
}

func (r *RazorpayService) handlePaymentFailed(event RazorpayWebhookEvent) error {
	paymentData, err := r.extractPaymentFromPayload(event.Payload)
	if err != nil {
		return err
	}

	user, err := r.getUserFromPayment(paymentData)
	if err != nil {
		return err
	}

	subscriptionEvent := &SubscriptionEvent{
		Type:     "payment.failed",
		UserID:   user.ID,
		Status:   "past_due",
		Provider: "razorpay",
	}

	if err := ApplySubscriptionUpdate(user, subscriptionEvent); err != nil {
		return fmt.Errorf("failed to apply subscription update: %w", err)
	}

	return r.db.UpdateUser(user)
}

// Helper methods to extract data from webhook payloads

func (r *RazorpayService) extractSubscriptionFromPayload(payload interface{}) (map[string]interface{}, error) {
	payloadMap, ok := payload.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid payload format")
	}

	subscription, ok := payloadMap["subscription"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("subscription not found in payload")
	}

	return subscription, nil
}

func (r *RazorpayService) extractPaymentFromPayload(payload interface{}) (map[string]interface{}, error) {
	payloadMap, ok := payload.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid payload format")
	}

	payment, ok := payloadMap["payment"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("payment not found in payload")
	}

	return payment, nil
}

func (r *RazorpayService) getUserFromSubscription(subscription map[string]interface{}) (*models.User, error) {
	subscriptionID, ok := subscription["id"].(string)
	if !ok {
		return nil, fmt.Errorf("subscription ID not found")
	}

	var user models.User
	err := r.db.DB.Where("subscription_id = ?", subscriptionID).First(&user).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find user with subscription ID: %w", err)
	}

	return &user, nil
}

func (r *RazorpayService) getUserFromPayment(payment map[string]interface{}) (*models.User, error) {
	// Try to get user from payment notes or subscription
	notes, ok := payment["notes"].(map[string]interface{})
	if ok {
		if userIDStr, exists := notes["user_id"].(string); exists {
			userID, err := strconv.ParseUint(userIDStr, 10, 32)
			if err == nil {
				return r.db.GetUserByID(uint(userID))
			}
		}
	}

	return nil, fmt.Errorf("user not found in payment data")
}