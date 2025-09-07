package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"twitter-sync/internal/auth"
	"twitter-sync/internal/config"
	"twitter-sync/internal/database"
	"twitter-sync/internal/middleware"
	"twitter-sync/internal/router"
	"twitter-sync/internal/services"
	"twitter-sync/internal/workers"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Set Gin mode
	gin.SetMode(cfg.GinMode)

	// Setup logger
	logger := logrus.New()
	if cfg.GinMode == "release" {
		logger.SetFormatter(&logrus.JSONFormatter{})
	}

	logger.Info("Starting TwitterSync server...")

	// Initialize database
	db, err := database.New(cfg)
	if err != nil {
		logger.WithError(err).Fatal("Failed to initialize database")
	}
	defer db.Close()

	// Initialize Redis
	redisOpt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		logger.WithError(err).Fatal("Failed to parse Redis URL")
	}

	redisClient := redis.NewClient(redisOpt)
	defer redisClient.Close()

	// Test Redis connection
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		logger.WithError(err).Fatal("Failed to connect to Redis")
	}

	// Initialize services
	jwtManager := auth.NewJWTManager(cfg.JWTSecret)
	twitterService := services.NewTwitterService(cfg)
	
	// Initialize payment provider factory
	paymentConfig := &services.PaymentProviderConfig{
		DefaultProvider: cfg.DefaultPaymentProvider,
		Stripe: &services.StripeConfig{
			SecretKey:     cfg.StripeSecretKey,
			WebhookSecret: cfg.StripeWebhookSecret,
			Enabled:       cfg.StripeEnabled,
		},
		Razorpay: &services.RazorpayConfig{
			KeyID:         cfg.RazorpayKeyID,
			KeySecret:     cfg.RazorpayKeySecret,
			WebhookSecret: cfg.RazorpayWebhookSecret,
			Enabled:       cfg.RazorpayEnabled,
		},
	}
	paymentFactory := services.NewPaymentProviderFactory(paymentConfig, db)
	
	syncService := services.NewSyncService(db, twitterService)
	usageService := services.NewUsageService(db)
	twitterSyncService := services.NewTwitterSyncService(db, usageService)

	// Initialize worker system
	worker := workers.NewWorker(redisClient, syncService)
	scheduledSyncManager := workers.NewScheduledSyncManager(worker, syncService, cfg.SyncInterval())

	// Initialize rate limiter
	rateLimiter := middleware.NewRateLimiter(redisClient, cfg.RateLimitRequests, cfg.RateLimitWindow)

	// Setup router
	r := router.SetupRouter(
		db,
		jwtManager,
		twitterService,
		paymentFactory,
		usageService,
		twitterSyncService,
		worker,
		redisClient,
		rateLimiter,
		cfg.FrontendURL,
	)

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start background workers
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup

	// Start sync workers
	for i := 0; i < cfg.SyncWorkerPoolSize; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			worker.Start(ctx, workerID)
		}(i)
	}

	// Start scheduled sync manager
	wg.Add(1)
	go func() {
		defer wg.Done()
		scheduledSyncManager.Start(ctx)
	}()

	// Start HTTP server
	go func() {
		logger.WithField("port", cfg.Port).Info("HTTP server starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("Failed to start HTTP server")
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Cancel worker context
	cancel()

	// Shutdown HTTP server
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.WithError(err).Error("Server forced to shutdown")
	}

	// Wait for workers to finish
	logger.Info("Waiting for background workers to finish...")
	wg.Wait()

	logger.Info("Server shutdown complete")
}

func init() {
	// Ensure required environment variables are set
	requiredEnvVars := []string{
		"JWT_SECRET",
		"TWITTER_CLIENT_ID",
		"TWITTER_CLIENT_SECRET",
	}
	
	// Check if at least one payment provider is configured
	hasStripe := os.Getenv("STRIPE_SECRET_KEY") != ""
	hasRazorpay := os.Getenv("RAZORPAY_KEY_ID") != "" && os.Getenv("RAZORPAY_KEY_SECRET") != ""
	
	if !hasStripe && !hasRazorpay {
		fmt.Fprintf(os.Stderr, "At least one payment provider (Stripe or Razorpay) must be configured\n")
		os.Exit(1)
	}

	for _, envVar := range requiredEnvVars {
		if os.Getenv(envVar) == "" {
			fmt.Fprintf(os.Stderr, "Required environment variable %s is not set\n", envVar)
			os.Exit(1)
		}
	}
}