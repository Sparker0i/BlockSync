package services

import (
	"fmt"
	"time"

	"twitter-sync/internal/database"
	"twitter-sync/internal/models"

	"github.com/sirupsen/logrus"
)

type SyncService struct {
	db      *database.Database
	twitter *TwitterService
	logger  *logrus.Logger
}

func NewSyncService(db *database.Database, twitter *TwitterService) *SyncService {
	return &SyncService{
		db:      db,
		twitter: twitter,
		logger:  logrus.New(),
	}
}

// SyncUserBlocklists synchronizes blocklists between all accounts for a user
func (s *SyncService) SyncUserBlocklists(userID uint) error {
	user, err := s.db.GetUserByID(userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}

	if len(user.TwitterAccounts) < 2 {
		return fmt.Errorf("user must have at least 2 connected accounts to sync")
	}

	// Find the source account (the one marked as source, or the first one)
	var sourceAccount *models.TwitterAccount
	var targetAccounts []models.TwitterAccount

	for i := range user.TwitterAccounts {
		account := &user.TwitterAccounts[i]
		if account.IsSourceAccount {
			sourceAccount = account
		} else {
			targetAccounts = append(targetAccounts, *account)
		}
	}

	// If no source account is marked, use the first account
	if sourceAccount == nil && len(user.TwitterAccounts) > 0 {
		sourceAccount = &user.TwitterAccounts[0]
		targetAccounts = user.TwitterAccounts[1:]
	}

	s.logger.WithFields(logrus.Fields{
		"user_id": userID,
		"source_account": sourceAccount.Username,
		"target_accounts": len(targetAccounts),
	}).Info("Starting blocklist sync")

	// Get the source account's blocklist
	sourceBlockedUsers, err := s.twitter.GetBlockedUsers(sourceAccount)
	if err != nil {
		return fmt.Errorf("failed to get source blocklist: %w", err)
	}

	// Create sync jobs for each target account
	totalAdded := 0
	totalRemoved := 0

	for _, targetAccount := range targetAccounts {
		job := &models.SyncJob{
			UserID:           userID,
			TwitterAccountID: targetAccount.ID,
			Status:           models.SyncJobProcessing,
			StartedAt:        &[]time.Time{time.Now()}[0],
		}

		if err := s.db.CreateSyncJob(job); err != nil {
			s.logger.WithError(err).Error("Failed to create sync job")
			continue
		}

		added, removed, err := s.syncAccountBlocklist(&targetAccount, sourceBlockedUsers)
		if err != nil {
			job.Status = models.SyncJobFailed
			job.ErrorMessage = err.Error()
			job.CompletedAt = &[]time.Time{time.Now()}[0]
			s.db.UpdateSyncJob(job)
			
			s.logger.WithError(err).WithFields(logrus.Fields{
				"target_account": targetAccount.Username,
				"job_id": job.ID,
			}).Error("Failed to sync account")
			continue
		}

		// Update job with results
		job.Status = models.SyncJobCompleted
		job.BlocksAdded = added
		job.BlocksRemoved = removed
		job.CompletedAt = &[]time.Time{time.Now()}[0]
		s.db.UpdateSyncJob(job)

		// Update last sync time
		targetAccount.LastSyncAt = &[]time.Time{time.Now()}[0]
		s.db.UpdateTwitterAccount(&targetAccount)

		totalAdded += added
		totalRemoved += removed

		s.logger.WithFields(logrus.Fields{
			"target_account": targetAccount.Username,
			"blocks_added": added,
			"blocks_removed": removed,
		}).Info("Account sync completed")
	}

	// Update source account sync time
	sourceAccount.LastSyncAt = &[]time.Time{time.Now()}[0]
	s.db.UpdateTwitterAccount(sourceAccount)

	s.logger.WithFields(logrus.Fields{
		"user_id": userID,
		"total_added": totalAdded,
		"total_removed": totalRemoved,
	}).Info("User blocklist sync completed")

	return nil
}

// syncAccountBlocklist syncs a single account's blocklist with the source list
func (s *SyncService) syncAccountBlocklist(targetAccount *models.TwitterAccount, sourceBlocked []TwitterBlockedUser) (int, int, error) {
	// Get current blocklist for target account
	currentBlocked, err := s.twitter.GetBlockedUsers(targetAccount)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get current blocklist: %w", err)
	}

	// Create maps for efficient lookup
	sourceMap := make(map[string]TwitterBlockedUser)
	for _, user := range sourceBlocked {
		sourceMap[user.ID] = user
	}

	currentMap := make(map[string]TwitterBlockedUser)
	for _, user := range currentBlocked {
		currentMap[user.ID] = user
	}

	// Find users to block (in source but not in current)
	var usersToBlock []string
	for userID := range sourceMap {
		if _, exists := currentMap[userID]; !exists {
			usersToBlock = append(usersToBlock, userID)
		}
	}

	// Find users to unblock (in current but not in source)
	var usersToUnblock []string
	for userID := range currentMap {
		if _, exists := sourceMap[userID]; !exists {
			usersToUnblock = append(usersToUnblock, userID)
		}
	}

	// Perform bulk operations
	blocksAdded := 0
	blocksRemoved := 0

	if len(usersToBlock) > 0 {
		if err := s.twitter.BulkBlockUsers(targetAccount, usersToBlock); err != nil {
			return 0, 0, fmt.Errorf("failed to block users: %w", err)
		}
		blocksAdded = len(usersToBlock)

		// Update database
		var blockedUsers []models.BlockedUser
		for _, userID := range usersToBlock {
			if user, exists := sourceMap[userID]; exists {
				blockedUsers = append(blockedUsers, models.BlockedUser{
					TwitterAccountID: targetAccount.ID,
					BlockedTwitterID: userID,
					BlockedUsername:  user.Username,
					BlockedAt:       time.Now(),
				})
			}
		}
		if err := s.db.BulkCreateBlockedUsers(blockedUsers); err != nil {
			s.logger.WithError(err).Warn("Failed to update blocked users in database")
		}
	}

	if len(usersToUnblock) > 0 {
		if err := s.twitter.BulkUnblockUsers(targetAccount, usersToUnblock); err != nil {
			return blocksAdded, 0, fmt.Errorf("failed to unblock users: %w", err)
		}
		blocksRemoved = len(usersToUnblock)

		// Update database
		if err := s.db.BulkDeleteBlockedUsers(targetAccount.ID, usersToUnblock); err != nil {
			s.logger.WithError(err).Warn("Failed to remove blocked users from database")
		}
	}

	return blocksAdded, blocksRemoved, nil
}

// ProcessPendingSyncJobs processes pending sync jobs from the queue
func (s *SyncService) ProcessPendingSyncJobs(limit int) error {
	jobs, err := s.db.GetPendingSyncJobs(limit)
	if err != nil {
		return fmt.Errorf("failed to get pending sync jobs: %w", err)
	}

	for _, job := range jobs {
		// Mark job as processing
		job.Status = models.SyncJobProcessing
		job.StartedAt = &[]time.Time{time.Now()}[0]
		if err := s.db.UpdateSyncJob(&job); err != nil {
			s.logger.WithError(err).Error("Failed to update job status")
			continue
		}

		// Process the job
		err := s.SyncUserBlocklists(job.UserID)
		
		// Update job status
		if err != nil {
			job.Status = models.SyncJobFailed
			job.ErrorMessage = err.Error()
			s.logger.WithError(err).WithField("job_id", job.ID).Error("Sync job failed")
		} else {
			job.Status = models.SyncJobCompleted
		}
		
		job.CompletedAt = &[]time.Time{time.Now()}[0]
		s.db.UpdateSyncJob(&job)
	}

	return nil
}

// ScheduleSyncForAccount creates a sync job for a specific account
func (s *SyncService) ScheduleSyncForAccount(userID, accountID uint) error {
	job := &models.SyncJob{
		UserID:           userID,
		TwitterAccountID: accountID,
		Status:           models.SyncJobPending,
	}

	return s.db.CreateSyncJob(job)
}

// GetAccountsNeedingSync returns accounts that need to be synced based on their schedule
func (s *SyncService) GetAccountsNeedingSync() ([]models.TwitterAccount, error) {
	return s.db.GetAccountsNeedingSync()
}