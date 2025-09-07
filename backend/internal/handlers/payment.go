package handlers

import (
	"io"
	"net/http"

	"twitter-sync/internal/middleware"
	"twitter-sync/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type PaymentHandler struct {
	paymentFactory *services.PaymentProviderFactory
	logger         *logrus.Logger
}

type CreateCheckoutRequest struct {
	PlanID   string `json:"plan_id" binding:"required"`
	Provider string `json:"provider,omitempty"` // Optional: stripe, razorpay
	Currency string `json:"currency,omitempty"` // Optional: USD, INR
	Country  string `json:"country,omitempty"`  // Optional: US, IN
}

func NewPaymentHandler(paymentFactory *services.PaymentProviderFactory) *PaymentHandler {
	return &PaymentHandler{
		paymentFactory: paymentFactory,
		logger:         logrus.New(),
	}
}

// CreateCheckoutSession creates a checkout session using the appropriate provider
func (h *PaymentHandler) CreateCheckoutSession(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req CreateCheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get frontend URL from request headers or use default
	origin := c.GetHeader("Origin")
	if origin == "" {
		origin = "http://localhost:3000"
	}

	successURL := origin + "/dashboard?payment=success"
	cancelURL := origin + "/pricing?payment=canceled"

	// If no provider specified, let factory choose based on currency/country
	if req.Provider == "" {
		response, err := h.paymentFactory.CreateCheckoutForUser(
			userID, req.PlanID, successURL, cancelURL, req.Country, req.Currency,
		)
		if err != nil {
			h.logger.WithError(err).Error("Failed to create checkout session")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create checkout session"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"session_id":   response.SessionID,
			"checkout_url": response.CheckoutURL,
			"provider":     response.Provider,
			"metadata":     response.Metadata,
		})
		return
	}

	// Use specific provider
	provider, err := h.paymentFactory.GetProvider(req.Provider)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment provider"})
		return
	}

	response, err := provider.CreateCheckoutSession(userID, req.PlanID, successURL, cancelURL)
	if err != nil {
		h.logger.WithError(err).Error("Failed to create checkout session")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create checkout session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id":   response.SessionID,
		"checkout_url": response.CheckoutURL,
		"provider":     response.Provider,
		"metadata":     response.Metadata,
	})
}

// HandleStripeWebhook handles Stripe webhook events
func (h *PaymentHandler) HandleStripeWebhook(c *gin.Context) {
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		h.logger.WithError(err).Error("Failed to read Stripe webhook payload")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read payload"})
		return
	}

	signature := c.GetHeader("Stripe-Signature")
	if signature == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing Stripe signature"})
		return
	}

	if err := h.paymentFactory.HandleWebhookForProvider("stripe", payload, signature); err != nil {
		h.logger.WithError(err).Error("Failed to handle Stripe webhook")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Webhook handling failed"})
		return
	}

	c.Status(http.StatusOK)
}

// HandleRazorpayWebhook handles Razorpay webhook events
func (h *PaymentHandler) HandleRazorpayWebhook(c *gin.Context) {
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		h.logger.WithError(err).Error("Failed to read Razorpay webhook payload")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read payload"})
		return
	}

	signature := c.GetHeader("X-Razorpay-Signature")
	if signature == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing Razorpay signature"})
		return
	}

	if err := h.paymentFactory.HandleWebhookForProvider("razorpay", payload, signature); err != nil {
		h.logger.WithError(err).Error("Failed to handle Razorpay webhook")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Webhook handling failed"})
		return
	}

	c.Status(http.StatusOK)
}

// GetSubscriptionPlans returns available subscription plans with multi-currency support
func (h *PaymentHandler) GetSubscriptionPlans(c *gin.Context) {
	currency := c.DefaultQuery("currency", "USD")
	country := c.DefaultQuery("country", "US")

	plans := services.GetMultiProviderPricingPlans()
	
	// Filter plans based on currency availability and add provider information
	var response []gin.H
	
	for _, plan := range plans {
		planResponse := gin.H{
			"id":          plan.ID,
			"name":        plan.Name,
			"description": plan.Description,
			"features":    plan.Features,
			"limits":      plan.Limits,
			"pricing":     make(map[string]gin.H),
		}
		
		// Add pricing for each available currency
		for curr, price := range plan.Pricing {
			planResponse["pricing"].(map[string]gin.H)[curr] = gin.H{
				"amount":      price.Amount,
				"currency":    price.Currency,
				"interval":    price.Interval,
				"stripe_id":   price.StripeID,
				"razorpay_id": price.RazorpayID,
			}
		}
		
		// Set current currency as default if available
		if price, exists := plan.Pricing[currency]; exists {
			planResponse["price"] = price.Amount
			planResponse["currency"] = price.Currency
			planResponse["interval"] = price.Interval
		} else if price, exists := plan.Pricing["USD"]; exists {
			planResponse["price"] = price.Amount
			planResponse["currency"] = price.Currency
			planResponse["interval"] = price.Interval
		}
		
		response = append(response, planResponse)
	}

	// Add provider information
	providers := h.paymentFactory.GetProviderCapabilities()
	
	c.JSON(http.StatusOK, gin.H{
		"plans":     response,
		"providers": providers,
		"currency":  currency,
		"country":   country,
	})
}

// GetPaymentProviders returns available payment providers and their capabilities
func (h *PaymentHandler) GetPaymentProviders(c *gin.Context) {
	providers := h.paymentFactory.GetProviderCapabilities()
	availableProviders := h.paymentFactory.ListAvailableProviders()

	c.JSON(http.StatusOK, gin.H{
		"providers":           providers,
		"available_providers": availableProviders,
	})
}

// GetCurrentSubscription returns the user's current subscription details
func (h *PaymentHandler) GetCurrentSubscription(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// This would typically fetch subscription details from the payment provider
	// For now, we'll return basic info from our database
	// TODO: Implement actual subscription fetching from providers

	c.JSON(http.StatusOK, gin.H{
		"message": "Current subscription endpoint - TODO: Implement subscription fetching from multiple providers",
		"user_id": userID,
	})
}