package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"twitter-sync/internal/database"
	"twitter-sync/internal/models"

	"github.com/sirupsen/logrus"
)

type TwitterSyncService struct {
	db           *database.Database
	usageService *UsageService
	logger       *logrus.Logger
}

// Using TwitterUser and TwitterBlockedUsersResponse from twitter.go

func NewTwitterSyncService(db *database.Database, usageService *UsageService) *TwitterSyncService {
	return &TwitterSyncService{
		db:           db,
		usageService: usageService,
		logger:       logrus.New(),
	}
}

// SyncExternalUnblocks detects unblocks made directly on Twitter and updates our database
func (s *TwitterSyncService) SyncExternalUnblocks(ctx context.Context, account *models.TwitterAccount) error {
	s.logger.WithFields(logrus.Fields{
		"user_id":    account.UserID,
		"account_id": account.ID,
		"username":   account.Username,
	}).Info("Starting external unblock sync")

	// Get current blocked users from Twitter API
	currentlyBlockedIDs, err := s.fetchCurrentBlockedUsers(account)
	if err != nil {
		return fmt.Errorf("failed to fetch currently blocked users: %w", err)
	}

	// Get blocked users from our database
	var dbBlockedUsers []models.BlockedUser
	err = s.db.DB.Where("twitter_account_id = ?", account.ID).Find(&dbBlockedUsers).Error
	if err != nil {
		return fmt.Errorf("failed to get blocked users from database: %w", err)
	}

	// Create a map of currently blocked IDs for quick lookup
	currentlyBlockedMap := make(map[string]bool)
	for _, id := range currentlyBlockedIDs {
		currentlyBlockedMap[id] = true
	}

	// Find users that are in our database but no longer blocked on Twitter
	var externalUnblocks []models.BlockedUser
	for _, dbUser := range dbBlockedUsers {
		if !currentlyBlockedMap[dbUser.BlockedTwitterID] {
			externalUnblocks = append(externalUnblocks, dbUser)
		}
	}

	if len(externalUnblocks) == 0 {
		s.logger.WithField("account_id", account.ID).Info("No external unblocks detected")
		return nil
	}

	s.logger.WithFields(logrus.Fields{
		"account_id":        account.ID,
		"external_unblocks": len(externalUnblocks),
	}).Info("External unblocks detected")

	// Process external unblocks
	for _, blockedUser := range externalUnblocks {
		// Remove from our database
		if err := s.db.DB.Delete(&blockedUser).Error; err != nil {
			s.logger.WithError(err).WithFields(logrus.Fields{
				"blocked_user_id": blockedUser.ID,
				"blocked_twitter_id": blockedUser.BlockedTwitterID,
			}).Error("Failed to remove externally unblocked user from database")
			continue
		}

		s.logger.WithFields(logrus.Fields{
			"account_id":         account.ID,
			"blocked_twitter_id": blockedUser.BlockedTwitterID,
			"blocked_username":   blockedUser.BlockedUsername,
		}).Info("Removed externally unblocked user from database")
	}

	// Track unblocks in usage (for statistics, doesn't count toward limit)
	if err := s.usageService.TrackBlocksRemoved(account.UserID, len(externalUnblocks)); err != nil {
		s.logger.WithError(err).WithField("user_id", account.UserID).Error("Failed to track external unblocks in usage")
	}

	return nil
}

// fetchCurrentBlockedUsers gets the list of currently blocked users from Twitter API
func (s *TwitterSyncService) fetchCurrentBlockedUsers(account *models.TwitterAccount) ([]string, error) {
	var allBlockedIDs []string
	nextToken := ""
	
	for {
		url := fmt.Sprintf("https://api.twitter.com/2/users/%s/blocking", account.TwitterID)
		
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		// Add authorization header
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", account.AccessToken))
		
		// Add pagination token if exists
		if nextToken != "" {
			q := req.URL.Query()
			q.Add("pagination_token", nextToken)
			req.URL.RawQuery = q.Encode()
		}

		client := &http.Client{Timeout: 30 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to make request: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusUnauthorized {
			return nil, fmt.Errorf("unauthorized: token may be expired")
		}

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
		}

		var response TwitterBlockedUsersResponse
		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}

		// Add blocked user IDs to our list
		for _, user := range response.Data {
			allBlockedIDs = append(allBlockedIDs, user.ID)
		}

		// Check if there are more pages
		if response.Meta.NextToken == "" {
			break
		}
		nextToken = response.Meta.NextToken

		// Rate limiting: Twitter API allows 15 requests per 15 minutes for this endpoint
		// Add a small delay between requests
		time.Sleep(1 * time.Second)
	}

	s.logger.WithFields(logrus.Fields{
		"account_id":    account.ID,
		"blocked_count": len(allBlockedIDs),
	}).Info("Fetched currently blocked users from Twitter API")

	return allBlockedIDs, nil
}

// SyncAllAccountsExternalUnblocks syncs external unblocks for all accounts of a user
func (s *TwitterSyncService) SyncAllAccountsExternalUnblocks(ctx context.Context, userID uint) error {
	// Get user's Twitter accounts
	var accounts []models.TwitterAccount
	err := s.db.DB.Where("user_id = ? AND sync_enabled = ?", userID, true).Find(&accounts).Error
	if err != nil {
		return fmt.Errorf("failed to get user accounts: %w", err)
	}

	var syncErrors []string
	for _, account := range accounts {
		if err := s.SyncExternalUnblocks(ctx, &account); err != nil {
			syncErrors = append(syncErrors, fmt.Sprintf("account %s: %v", account.Username, err))
			s.logger.WithError(err).WithField("account_id", account.ID).Error("Failed to sync external unblocks for account")
		}
	}

	if len(syncErrors) > 0 {
		return fmt.Errorf("sync errors: %v", syncErrors)
	}

	return nil
}

// ScheduledSyncExternalUnblocks can be called by a background job to periodically sync unblocks
func (s *TwitterSyncService) ScheduledSyncExternalUnblocks(ctx context.Context) error {
	s.logger.Info("Starting scheduled sync of external unblocks")

	// Get all users with active subscriptions and enabled accounts
	var users []models.User
	err := s.db.DB.Preload("TwitterAccounts", "sync_enabled = ?", true).Find(&users).Error
	if err != nil {
		return fmt.Errorf("failed to get users: %w", err)
	}

	totalErrors := 0
	totalSynced := 0

	for _, user := range users {
		if len(user.TwitterAccounts) == 0 {
			continue
		}

		if err := s.SyncAllAccountsExternalUnblocks(ctx, user.ID); err != nil {
			totalErrors++
			s.logger.WithError(err).WithField("user_id", user.ID).Error("Failed to sync external unblocks for user")
		} else {
			totalSynced++
		}

		// Add delay between users to avoid rate limits
		time.Sleep(2 * time.Second)
	}

	s.logger.WithFields(logrus.Fields{
		"total_synced": totalSynced,
		"total_errors": totalErrors,
	}).Info("Completed scheduled sync of external unblocks")

	return nil
}