package services

import (
	"fmt"
	"time"

	"twitter-sync/internal/database"
	"twitter-sync/internal/models"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type UsageService struct {
	db     *database.Database
	logger *logrus.Logger
}

type UsageStats struct {
	CurrentMonth     *models.MonthlyUsage `json:"current_month"`
	BlocksUsed       int                  `json:"blocks_used"`        // Only blocks count toward limit
	BlocksLimit      int                  `json:"blocks_limit"`
	UnblocksUsed     int                  `json:"unblocks_used"`      // For statistics only
	TotalOperations  int                  `json:"total_operations"`   // Blocks + Unblocks for display
	RemainingBlocks  int                  `json:"remaining_blocks"`
	PercentUsed      float64              `json:"percent_used"`
	CanAddBlocks     bool                 `json:"can_add_blocks"`
}

func NewUsageService(db *database.Database) *UsageService {
	return &UsageService{
		db:     db,
		logger: logrus.New(),
	}
}

// GetUserUsageStats returns current month usage statistics for a user
func (s *UsageService) GetUserUsageStats(userID uint) (*UsageStats, error) {
	user, err := s.db.GetUserByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	currentUsage, err := s.GetOrCreateCurrentMonthUsage(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get current month usage: %w", err)
	}

	blocksUsed := currentUsage.BlocksAdded     // Only blocks count toward limit
	unblocksUsed := currentUsage.BlocksRemoved  // For statistics
	totalOperations := currentUsage.TotalOperations() // Blocks + Unblocks
	blocksLimit := user.GetMonthlyBlockLimit()
	remainingBlocks := blocksLimit - blocksUsed
	if remainingBlocks < 0 {
		remainingBlocks = 0
	}

	percentUsed := 0.0
	if blocksLimit > 0 {
		percentUsed = (float64(blocksUsed) / float64(blocksLimit)) * 100
	}

	return &UsageStats{
		CurrentMonth:     currentUsage,
		BlocksUsed:       blocksUsed,
		BlocksLimit:      blocksLimit,
		UnblocksUsed:     unblocksUsed,
		TotalOperations:  totalOperations,
		RemainingBlocks:  remainingBlocks,
		PercentUsed:      percentUsed,
		CanAddBlocks:     remainingBlocks > 0,
	}, nil
}

// GetOrCreateCurrentMonthUsage gets or creates usage record for current month
func (s *UsageService) GetOrCreateCurrentMonthUsage(userID uint) (*models.MonthlyUsage, error) {
	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	var usage models.MonthlyUsage
	err := s.db.DB.Where("user_id = ? AND year = ? AND month = ?", userID, year, month).First(&usage).Error
	
	if err == gorm.ErrRecordNotFound {
		// Create new usage record for current month
		usage = models.MonthlyUsage{
			UserID:        userID,
			Year:          year,
			Month:         month,
			BlocksAdded:   0,
			BlocksRemoved: 0,
		}
		
		if err := s.db.DB.Create(&usage).Error; err != nil {
			return nil, fmt.Errorf("failed to create monthly usage record: %w", err)
		}
		
		s.logger.WithFields(logrus.Fields{
			"user_id": userID,
			"year":    year,
			"month":   month,
		}).Info("Created new monthly usage record")
		
		return &usage, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to query monthly usage: %w", err)
	}

	return &usage, nil
}

// CanUserAddBlocks checks if user can add more blocks within their limit
func (s *UsageService) CanUserAddBlocks(userID uint, count int) (bool, error) {
	user, err := s.db.GetUserByID(userID)
	if err != nil {
		return false, fmt.Errorf("failed to get user: %w", err)
	}

	currentUsage, err := s.GetOrCreateCurrentMonthUsage(userID)
	if err != nil {
		return false, fmt.Errorf("failed to get current month usage: %w", err)
	}

	return currentUsage.CanAddBlocks(count, user.GetMonthlyBlockLimit()), nil
}

// TrackBlocksAdded increments the blocks added counter for current month
func (s *UsageService) TrackBlocksAdded(userID uint, count int) error {
	if count <= 0 {
		return nil
	}

	currentUsage, err := s.GetOrCreateCurrentMonthUsage(userID)
	if err != nil {
		return fmt.Errorf("failed to get current month usage: %w", err)
	}

	// Update blocks added count
	currentUsage.BlocksAdded += count
	if err := s.db.DB.Save(currentUsage).Error; err != nil {
		return fmt.Errorf("failed to update blocks added count: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"user_id":      userID,
		"blocks_added": count,
		"total_blocks": currentUsage.TotalBlocks(),
	}).Info("Tracked blocks added")

	return nil
}

// TrackBlocksRemoved increments the blocks removed counter for current month
func (s *UsageService) TrackBlocksRemoved(userID uint, count int) error {
	if count <= 0 {
		return nil
	}

	currentUsage, err := s.GetOrCreateCurrentMonthUsage(userID)
	if err != nil {
		return fmt.Errorf("failed to get current month usage: %w", err)
	}

	// Update blocks removed count
	currentUsage.BlocksRemoved += count
	if err := s.db.DB.Save(currentUsage).Error; err != nil {
		return fmt.Errorf("failed to update blocks removed count: %w", err)
	}

	s.logger.WithFields(logrus.Fields{
		"user_id":        userID,
		"blocks_removed": count,
		"total_blocks":   currentUsage.TotalBlocks(),
	}).Info("Tracked blocks removed")

	return nil
}

// GetUserUsageHistory returns usage history for a user (last 12 months)
func (s *UsageService) GetUserUsageHistory(userID uint) ([]models.MonthlyUsage, error) {
	var usage []models.MonthlyUsage
	
	// Get last 12 months of usage data
	err := s.db.DB.Where("user_id = ?", userID).
		Order("year DESC, month DESC").
		Limit(12).
		Find(&usage).Error
		
	if err != nil {
		return nil, fmt.Errorf("failed to get usage history: %w", err)
	}

	return usage, nil
}

// CheckUsageLimitExceeded checks if user has exceeded their monthly limit
func (s *UsageService) CheckUsageLimitExceeded(userID uint) (bool, error) {
	stats, err := s.GetUserUsageStats(userID)
	if err != nil {
		return false, fmt.Errorf("failed to get usage stats: %w", err)
	}

	return stats.RemainingBlocks <= 0, nil
}

// ResetMonthlyUsage creates a new usage record for the current month (called by cron job)
func (s *UsageService) ResetMonthlyUsage() error {
	s.logger.Info("Starting monthly usage reset")
	
	// This would typically be called by a cron job at the start of each month
	// For now, it's just a placeholder that logs the event
	// In a production system, you might want to:
	// 1. Archive old usage data
	// 2. Send usage reports to users
	// 3. Reset any usage-based limitations
	
	s.logger.Info("Monthly usage reset completed")
	return nil
}