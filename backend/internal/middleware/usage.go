package middleware

import (
	"net/http"
	"strconv"

	"twitter-sync/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// UsageLimitMiddleware checks if user has exceeded their monthly block limits
func UsageLimitMiddleware(usageService *services.UsageService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user ID from context (set by auth middleware)
		userIDInterface, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User not authenticated",
			})
			c.Abort()
			return
		}

		userID, ok := userIDInterface.(uint)
		if !ok {
			// Try to parse as string if it's not uint
			if userIDStr, strOk := userIDInterface.(string); strOk {
				if parsedID, err := strconv.ParseUint(userIDStr, 10, 32); err == nil {
					userID = uint(parsedID)
				} else {
					logrus.WithError(err).Error("Failed to parse user ID from context")
					c.JSON(http.StatusInternalServerError, gin.H{
						"error": "Invalid user ID format",
					})
					c.Abort()
					return
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Invalid user ID in context",
				})
				c.Abort()
				return
			}
		}

		// Check if user has exceeded their monthly limit
		exceeded, err := usageService.CheckUsageLimitExceeded(userID)
		if err != nil {
			logrus.WithError(err).WithField("user_id", userID).Error("Failed to check usage limit")
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to check usage limits",
			})
			c.Abort()
			return
		}

		if exceeded {
			// Get usage stats to provide detailed information
			stats, err := usageService.GetUserUsageStats(userID)
			if err != nil {
				logrus.WithError(err).WithField("user_id", userID).Error("Failed to get usage stats")
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error":   "Monthly block limit exceeded",
					"message": "You have reached your monthly limit of blocked accounts. Please upgrade your plan or wait until next month.",
				})
				c.Abort()
				return
			}

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":           "Monthly block limit exceeded",
				"message":         "You have reached your monthly limit of blocked accounts. Please upgrade your plan or wait until next month.",
				"blocks_used":     stats.BlocksUsed,
				"blocks_limit":    stats.BlocksLimit,
				"percent_used":    stats.PercentUsed,
				"upgrade_required": true,
			})
			c.Abort()
			return
		}

		// Add usage stats to context for handlers to use
		stats, err := usageService.GetUserUsageStats(userID)
		if err != nil {
			logrus.WithError(err).WithField("user_id", userID).Warn("Failed to get usage stats for context")
		} else {
			c.Set("usage_stats", stats)
		}

		c.Next()
	}
}

// CheckBlocksQuotaMiddleware checks if user can add a specific number of blocks
func CheckBlocksQuotaMiddleware(usageService *services.UsageService, estimatedBlocks int) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDInterface, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User not authenticated",
			})
			c.Abort()
			return
		}

		userID, ok := userIDInterface.(uint)
		if !ok {
			if userIDStr, strOk := userIDInterface.(string); strOk {
				if parsedID, err := strconv.ParseUint(userIDStr, 10, 32); err == nil {
					userID = uint(parsedID)
				} else {
					c.JSON(http.StatusInternalServerError, gin.H{
						"error": "Invalid user ID format",
					})
					c.Abort()
					return
				}
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Invalid user ID in context",
				})
				c.Abort()
				return
			}
		}

		// Check if user can add the estimated number of blocks
		canAdd, err := usageService.CanUserAddBlocks(userID, estimatedBlocks)
		if err != nil {
			logrus.WithError(err).WithField("user_id", userID).Error("Failed to check if user can add blocks")
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to check block quota",
			})
			c.Abort()
			return
		}

		if !canAdd {
			stats, err := usageService.GetUserUsageStats(userID)
			if err != nil {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error":   "Insufficient block quota",
					"message": "This operation would exceed your monthly block limit. Please upgrade your plan.",
				})
				c.Abort()
				return
			}

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":            "Insufficient block quota",
				"message":          "This operation would exceed your monthly block limit. Please upgrade your plan.",
				"blocks_used":      stats.BlocksUsed,
				"blocks_limit":     stats.BlocksLimit,
				"remaining_blocks": stats.RemainingBlocks,
				"estimated_blocks": estimatedBlocks,
				"upgrade_required": true,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}