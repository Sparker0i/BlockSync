package router

import (
	"twitter-sync/internal/auth"
	"twitter-sync/internal/database"
	"twitter-sync/internal/handlers"
	"twitter-sync/internal/middleware"
	"twitter-sync/internal/services"
	"twitter-sync/internal/workers"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func SetupRouter(
	db *database.Database,
	jwtManager *auth.JWTManager,
	twitterService *services.TwitterService,
	paymentFactory *services.PaymentProviderFactory,
	usageService *services.UsageService,
	twitterSyncService *services.TwitterSyncService,
	worker *workers.Worker,
	redis *redis.Client,
	rateLimiter *middleware.RateLimiter,
	frontendURL string,
) *gin.Engine {
	r := gin.New()

	// Middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORSMiddleware(frontendURL))

	// Rate limiting
	r.Use(rateLimiter.Middleware())

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(db, jwtManager)
	twitterHandler := handlers.NewTwitterHandler(db, twitterService, worker)
	paymentHandler := handlers.NewPaymentHandler(paymentFactory)
	healthHandler := handlers.NewHealthHandler(db, redis, worker)

	// Health endpoints (no auth required)
	r.GET("/health", healthHandler.Health)
	r.GET("/ready", healthHandler.Ready)
	r.GET("/live", healthHandler.Live)

	// API routes
	api := r.Group("/api/v1")
	{
		// Public auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}

		// Public subscription routes
		subscription := api.Group("/subscription")
		{
			subscription.GET("/plans", paymentHandler.GetSubscriptionPlans)
		}

		// Payment provider routes
		payment := api.Group("/payment")
		{
			payment.GET("/providers", paymentHandler.GetPaymentProviders)
		}

		// Payment webhooks (no auth, but signature verification)
		api.POST("/webhooks/stripe", paymentHandler.HandleStripeWebhook)
		api.POST("/webhooks/razorpay", paymentHandler.HandleRazorpayWebhook)

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		protected.Use(rateLimiter.UserBasedMiddleware()) // Apply user-based rate limiting
		{
			// User profile routes
			user := protected.Group("/user")
			{
				user.GET("/profile", authHandler.GetProfile)
				user.PUT("/profile", authHandler.UpdateProfile)
			}

			// Twitter account management
			twitter := protected.Group("/twitter")
			{
				twitter.GET("/auth-url", twitterHandler.GetAuthURL)
				twitter.POST("/callback", twitterHandler.HandleCallback)
				twitter.GET("/accounts", twitterHandler.GetAccounts)
				twitter.PUT("/accounts/:id", twitterHandler.UpdateAccount)
				twitter.DELETE("/accounts/:id", twitterHandler.DeleteAccount)
				twitter.POST("/sync", twitterHandler.TriggerSync)
				twitter.GET("/sync-history", twitterHandler.GetSyncHistory)
			}

			// Subscription management
			billing := protected.Group("/billing")
			{
				billing.POST("/checkout", paymentHandler.CreateCheckoutSession)
				billing.GET("/subscription", paymentHandler.GetCurrentSubscription)
			}

			// Usage tracking
			usage := protected.Group("/usage")
			{
				usage.GET("/", healthHandler.Health) // Temporary placeholder. Delete after implementation below
				// TODO: Add usage endpoints when implemented
			}
		}
	}

	// Catch-all route for SPA
	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"error":   "Route not found",
			"path":    c.Request.URL.Path,
			"method":  c.Request.Method,
			"message": "The requested API endpoint does not exist",
		})
	})

	return r
}
