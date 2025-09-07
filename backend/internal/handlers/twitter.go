package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"strconv"
	"time"

	"twitter-sync/internal/database"
	"twitter-sync/internal/middleware"
	"twitter-sync/internal/models"
	"twitter-sync/internal/services"
	"twitter-sync/internal/workers"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type TwitterHandler struct {
	db             *database.Database
	twitterService *services.TwitterService
	worker         *workers.Worker
	logger         *logrus.Logger
	states         map[string]uint // In production, use Redis for state storage
}

func NewTwitterHandler(db *database.Database, twitterService *services.TwitterService, worker *workers.Worker) *TwitterHandler {
	return &TwitterHandler{
		db:             db,
		twitterService: twitterService,
		worker:         worker,
		logger:         logrus.New(),
		states:         make(map[string]uint),
	}
}

// GetAuthURL generates Twitter OAuth URL
func (h *TwitterHandler) GetAuthURL(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Check if user can connect more accounts
	user, err := h.db.GetUserByID(userID)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get user")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	if !user.CanConnectMoreAccounts() {
		c.JSON(http.StatusForbidden, gin.H{
			"error":   "Account limit reached. Upgrade your subscription to connect more accounts.",
			"limit":   user.ConnectedAccountsLimit,
			"current": len(user.TwitterAccounts),
		})
		return
	}

	// Generate random state parameter
	stateBytes := make([]byte, 32)
	if _, err := rand.Read(stateBytes); err != nil {
		h.logger.WithError(err).Error("Failed to generate state parameter")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	state := base64.URLEncoding.EncodeToString(stateBytes)

	// Store state with user ID (in production, use Redis with TTL)
	h.states[state] = userID

	authURL := h.twitterService.GetAuthURL(state)

	c.JSON(http.StatusOK, gin.H{
		"auth_url": authURL,
		"state":    state,
	})
}

// HandleCallback handles Twitter OAuth callback
func (h *TwitterHandler) HandleCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")

	if code == "" || state == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing code or state parameter"})
		return
	}

	// Verify state parameter
	userID, exists := h.states[state]
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state parameter"})
		return
	}

	// Clean up state
	delete(h.states, state)

	// Exchange code for token
	token, err := h.twitterService.ExchangeCode(code)
	if err != nil {
		h.logger.WithError(err).Error("Failed to exchange code for token")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to authenticate with Twitter"})
		return
	}

	// Get Twitter user info
	twitterUser, err := h.twitterService.GetUser(token)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get Twitter user info")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get Twitter user info"})
		return
	}

	// Check if this Twitter account is already connected
	existingAccount, err := h.db.GetTwitterAccountByTwitterID(twitterUser.ID)
	if err == nil && existingAccount != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "This Twitter account is already connected"})
		return
	}

	// Create new Twitter account record
	twitterAccount := &models.TwitterAccount{
		UserID:          userID,
		TwitterID:       twitterUser.ID,
		Username:        twitterUser.Username,
		DisplayName:     twitterUser.Name,
		ProfileImageURL: twitterUser.ProfileImageURL,
		AccessToken:     token.AccessToken,
		RefreshToken:    token.RefreshToken,
		SyncEnabled:     true,
	}

	if !token.Expiry.IsZero() {
		twitterAccount.TokenExpiry = &token.Expiry
	}

	// If this is the user's first account, make it the source account
	user, _ := h.db.GetUserByID(userID)
	if len(user.TwitterAccounts) == 0 {
		twitterAccount.IsSourceAccount = true
	}

	if err := h.db.CreateTwitterAccount(twitterAccount); err != nil {
		h.logger.WithError(err).Error("Failed to create Twitter account")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save Twitter account"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Twitter account connected successfully",
		"account": twitterAccount,
	})
}

// GetAccounts returns all connected Twitter accounts for the user
func (h *TwitterHandler) GetAccounts(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	accounts, err := h.db.GetTwitterAccountsByUserID(userID)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get Twitter accounts")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	// Remove sensitive information
	for i := range accounts {
		accounts[i].AccessToken = ""
		accounts[i].RefreshToken = ""
	}

	c.JSON(http.StatusOK, gin.H{"accounts": accounts})
}

// UpdateAccount updates a Twitter account's settings
func (h *TwitterHandler) UpdateAccount(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	accountIDStr := c.Param("id")
	accountID, err := strconv.ParseUint(accountIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
		return
	}

	var req struct {
		SyncEnabled     *bool `json:"sync_enabled"`
		IsSourceAccount *bool `json:"is_source_account"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get the account
	account, err := h.db.GetTwitterAccountByID(uint(accountID))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
			return
		}
		h.logger.WithError(err).Error("Failed to get Twitter account")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	// Check ownership
	if account.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// Update fields
	if req.SyncEnabled != nil {
		account.SyncEnabled = *req.SyncEnabled
	}

	if req.IsSourceAccount != nil && *req.IsSourceAccount {
		// If setting as source account, unset other source accounts for this user
		userAccounts, err := h.db.GetTwitterAccountsByUserID(userID)
		if err == nil {
			for _, acc := range userAccounts {
				if acc.ID != account.ID && acc.IsSourceAccount {
					acc.IsSourceAccount = false
					h.db.UpdateTwitterAccount(&acc)
				}
			}
		}
		account.IsSourceAccount = true
	} else if req.IsSourceAccount != nil {
		account.IsSourceAccount = false
	}

	if err := h.db.UpdateTwitterAccount(account); err != nil {
		h.logger.WithError(err).Error("Failed to update Twitter account")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update account"})
		return
	}

	// Remove sensitive information
	account.AccessToken = ""
	account.RefreshToken = ""

	c.JSON(http.StatusOK, gin.H{"account": account})
}

// DeleteAccount removes a Twitter account connection
func (h *TwitterHandler) DeleteAccount(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	accountIDStr := c.Param("id")
	accountID, err := strconv.ParseUint(accountIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid account ID"})
		return
	}

	// Get the account
	account, err := h.db.GetTwitterAccountByID(uint(accountID))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
			return
		}
		h.logger.WithError(err).Error("Failed to get Twitter account")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	// Check ownership
	if account.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// Delete the account
	if err := h.db.DeleteTwitterAccount(uint(accountID)); err != nil {
		h.logger.WithError(err).Error("Failed to delete Twitter account")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete account"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Account deleted successfully"})
}

// TriggerSync manually triggers a sync for the user's accounts
func (h *TwitterHandler) TriggerSync(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Check if user has at least 2 accounts
	user, err := h.db.GetUserByID(userID)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get user")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	if len(user.TwitterAccounts) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "You need at least 2 connected accounts to sync"})
		return
	}

	// Check sync frequency limits (prevent spam)
	var lastSyncTime time.Time
	for _, account := range user.TwitterAccounts {
		if account.LastSyncAt != nil && account.LastSyncAt.After(lastSyncTime) {
			lastSyncTime = *account.LastSyncAt
		}
	}

	if !lastSyncTime.IsZero() {
		timeSinceLastSync := time.Since(lastSyncTime)
		minInterval := user.GetSyncFrequency()

		// Allow manual sync if at least 10% of the interval has passed
		allowedInterval := time.Duration(float64(minInterval) * 0.1)

		if timeSinceLastSync < allowedInterval {
			remainingTime := allowedInterval - timeSinceLastSync
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":               "Sync rate limit exceeded",
				"retry_after_seconds": int(remainingTime.Seconds()),
			})
			return
		}
	}

	// Queue sync job
	if err := h.worker.QueueUserSync(userID); err != nil {
		h.logger.WithError(err).Error("Failed to queue sync job")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start sync"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Sync started successfully",
		"status":  "queued",
	})
}

// GetSyncHistory returns the sync history for the user
func (h *TwitterHandler) GetSyncHistory(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Parse pagination parameters
	limitStr := c.DefaultQuery("limit", "20")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit > 100 {
		limit = 20
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	jobs, err := h.db.GetSyncJobsByUserID(userID, limit, offset)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get sync jobs")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"jobs": jobs,
		"pagination": gin.H{
			"limit":  limit,
			"offset": offset,
			"total":  len(jobs),
		},
	})
}
