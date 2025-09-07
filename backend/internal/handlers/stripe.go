package handlers

import (
	"io"
	"net/http"

	"twitter-sync/internal/middleware"
	"twitter-sync/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type StripeHandler struct {
	stripeService *services.StripeService
	logger        *logrus.Logger
}

type CreateCheckoutSessionRequest struct {
	PriceID string `json:"price_id" binding:"required"`
}

func NewStripeHandler(stripeService *services.StripeService) *StripeHandler {
	return &StripeHandler{
		stripeService: stripeService,
		logger:        logrus.New(),
	}
}

// CreateCheckoutSession creates a Stripe checkout session
func (h *StripeHandler) CreateCheckoutSession(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req CreateCheckoutSessionRequest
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

	session, err := h.stripeService.CreateCheckoutSession(userID, req.PriceID, successURL, cancelURL)
	if err != nil {
		h.logger.WithError(err).Error("Failed to create checkout session")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create checkout session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id": session.SessionID,
		"url":        session.CheckoutURL,
	})
}

// HandleWebhook handles Stripe webhook events
func (h *StripeHandler) HandleWebhook(c *gin.Context) {
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		h.logger.WithError(err).Error("Failed to read webhook payload")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read payload"})
		return
	}

	signature := c.GetHeader("Stripe-Signature")
	if signature == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing Stripe signature"})
		return
	}

	if err := h.stripeService.HandleWebhook(payload, signature); err != nil {
		h.logger.WithError(err).Error("Failed to handle webhook")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Webhook handling failed"})
		return
	}

	c.Status(http.StatusOK)
}

// GetSubscriptionPlans returns available subscription plans
func (h *StripeHandler) GetSubscriptionPlans(c *gin.Context) {
	plans := []gin.H{
		{
			"id":                 "free",
			"name":               "Free",
			"price":              0,
			"currency":           "usd",
			"interval":           "month",
			"connected_accounts": 2,
			"sync_frequency":     "daily",
			"monthly_blocks":     10,
			"features": []string{
				"Connect up to 2 Twitter accounts",
				"Daily blocklist synchronization",
				"10 blocks per month (unblocks free)",
				"Basic support",
			},
			"stripe_price_id": nil,
		},
		{
			"id":                 "pro",
			"name":               "Pro",
			"price":              1999, // $19.99 in cents
			"currency":           "usd",
			"interval":           "month",
			"connected_accounts": 50,
			"sync_frequency":     "hourly",
			"monthly_blocks":     5000,
			"features": []string{
				"Connect up to 50 Twitter accounts",
				"Hourly blocklist synchronization",
				"5,000 blocks per month (unblocks free)",
				"Priority email support",
				"Advanced sync settings",
			},
			"stripe_price_id": "price_pro_monthly", // Replace with actual Stripe price ID
		},
		{
			"id":                 "enterprise",
			"name":               "Enterprise",
			"price":              9999, // $99.99 in cents
			"currency":           "usd",
			"interval":           "month",
			"connected_accounts": -1, // Unlimited
			"sync_frequency":     "real-time",
			"monthly_blocks":     50000,
			"features": []string{
				"Unlimited Twitter accounts",
				"Real-time blocklist synchronization",
				"50,000 blocks per month (unblocks free)",
				"Priority phone + email support",
				"Custom sync rules and filters",
				"API access for integrations",
				"Advanced analytics dashboard",
			},
			"stripe_price_id": "price_enterprise_monthly", // Replace with actual Stripe price ID
		},
	}

	c.JSON(http.StatusOK, gin.H{"plans": plans})
}

// GetCurrentSubscription returns the user's current subscription details
func (h *StripeHandler) GetCurrentSubscription(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// This would typically fetch subscription details from Stripe
	// For now, we'll return basic info from our database
	// TODO: Implement actual Stripe subscription fetching

	c.JSON(http.StatusOK, gin.H{
		"message": "Current subscription endpoint - TODO: Implement Stripe subscription fetching",
		"user_id": userID,
	})
}
