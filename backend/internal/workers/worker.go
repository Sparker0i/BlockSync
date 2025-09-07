package workers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"twitter-sync/internal/services"

	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type Worker struct {
	redis       *redis.Client
	syncService *services.SyncService
	logger      *logrus.Logger
	stopCh      chan struct{}
}

type SyncJobMessage struct {
	UserID    uint   `json:"user_id"`
	AccountID uint   `json:"account_id,omitempty"`
	Type      string `json:"type"` // "user" or "account"
}

const (
	SyncJobQueue = "sync_jobs"
)

func NewWorker(redisClient *redis.Client, syncService *services.SyncService) *Worker {
	return &Worker{
		redis:       redisClient,
		syncService: syncService,
		logger:      logrus.New(),
		stopCh:      make(chan struct{}),
	}
}

// Start begins processing jobs from the queue
func (w *Worker) Start(ctx context.Context, workerID int) {
	w.logger.WithField("worker_id", workerID).Info("Starting sync worker")

	for {
		select {
		case <-ctx.Done():
			w.logger.WithField("worker_id", workerID).Info("Worker context cancelled, shutting down")
			return
		case <-w.stopCh:
			w.logger.WithField("worker_id", workerID).Info("Worker stop signal received, shutting down")
			return
		default:
			if err := w.processJob(ctx, workerID); err != nil {
				w.logger.WithError(err).WithField("worker_id", workerID).Error("Failed to process job")
				// Sleep briefly before retrying to avoid tight loop on persistent errors
				time.Sleep(5 * time.Second)
			}
		}
	}
}

// Stop gracefully stops the worker
func (w *Worker) Stop() {
	close(w.stopCh)
}

// processJob processes a single job from the queue
func (w *Worker) processJob(ctx context.Context, workerID int) error {
	// Block and wait for a job (with timeout)
	result, err := w.redis.BLPop(ctx, 30*time.Second, SyncJobQueue).Result()
	if err != nil {
		if err == redis.Nil {
			// No job available, this is normal
			return nil
		}
		return fmt.Errorf("failed to pop job from queue: %w", err)
	}

	if len(result) != 2 {
		return fmt.Errorf("invalid result format from queue")
	}

	jobData := result[1]

	var msg SyncJobMessage
	if err := json.Unmarshal([]byte(jobData), &msg); err != nil {
		w.logger.WithError(err).WithField("job_data", jobData).Error("Failed to unmarshal job message")
		return fmt.Errorf("failed to unmarshal job message: %w", err)
	}

	w.logger.WithFields(logrus.Fields{
		"worker_id":  workerID,
		"user_id":    msg.UserID,
		"account_id": msg.AccountID,
		"type":       msg.Type,
	}).Info("Processing sync job")

	startTime := time.Now()

	// Process the job based on type
	switch msg.Type {
	case "user":
		err = w.syncService.SyncUserBlocklists(msg.UserID)
	case "account":
		err = w.syncService.ScheduleSyncForAccount(msg.UserID, msg.AccountID)
	default:
		err = fmt.Errorf("unknown job type: %s", msg.Type)
	}

	duration := time.Since(startTime)

	if err != nil {
		w.logger.WithError(err).WithFields(logrus.Fields{
			"worker_id":  workerID,
			"user_id":    msg.UserID,
			"account_id": msg.AccountID,
			"duration":   duration,
		}).Error("Job processing failed")

		// TODO: Implement retry logic with exponential backoff
		// For now, we'll just log the error and continue
		return nil
	}

	w.logger.WithFields(logrus.Fields{
		"worker_id":  workerID,
		"user_id":    msg.UserID,
		"account_id": msg.AccountID,
		"duration":   duration,
	}).Info("Job processed successfully")

	return nil
}

// QueueUserSync queues a sync job for a user's all accounts
func (w *Worker) QueueUserSync(userID uint) error {
	msg := SyncJobMessage{
		UserID: userID,
		Type:   "user",
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal job message: %w", err)
	}

	err = w.redis.RPush(context.Background(), SyncJobQueue, string(data)).Err()
	if err != nil {
		return fmt.Errorf("failed to queue job: %w", err)
	}

	w.logger.WithField("user_id", userID).Info("Queued user sync job")
	return nil
}

// QueueAccountSync queues a sync job for a specific account
func (w *Worker) QueueAccountSync(userID, accountID uint) error {
	msg := SyncJobMessage{
		UserID:    userID,
		AccountID: accountID,
		Type:      "account",
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal job message: %w", err)
	}

	err = w.redis.RPush(context.Background(), SyncJobQueue, string(data)).Err()
	if err != nil {
		return fmt.Errorf("failed to queue job: %w", err)
	}

	w.logger.WithFields(logrus.Fields{
		"user_id":    userID,
		"account_id": accountID,
	}).Info("Queued account sync job")

	return nil
}

// GetQueueLength returns the current queue length
func (w *Worker) GetQueueLength() (int64, error) {
	return w.redis.LLen(context.Background(), SyncJobQueue).Result()
}

// ScheduledSyncManager handles periodic sync scheduling
type ScheduledSyncManager struct {
	worker      *Worker
	syncService *services.SyncService
	logger      *logrus.Logger
	ticker      *time.Ticker
	stopCh      chan struct{}
}

func NewScheduledSyncManager(worker *Worker, syncService *services.SyncService, interval time.Duration) *ScheduledSyncManager {
	return &ScheduledSyncManager{
		worker:      worker,
		syncService: syncService,
		logger:      logrus.New(),
		ticker:      time.NewTicker(interval),
		stopCh:      make(chan struct{}),
	}
}

// Start begins the scheduled sync manager
func (s *ScheduledSyncManager) Start(ctx context.Context) {
	s.logger.Info("Starting scheduled sync manager")

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Scheduled sync manager context cancelled, shutting down")
			return
		case <-s.stopCh:
			s.logger.Info("Scheduled sync manager stop signal received, shutting down")
			return
		case <-s.ticker.C:
			s.scheduleOverdueAccounts()
		}
	}
}

// Stop gracefully stops the scheduled sync manager
func (s *ScheduledSyncManager) Stop() {
	s.ticker.Stop()
	close(s.stopCh)
}

// scheduleOverdueAccounts finds accounts that need syncing and queues them
func (s *ScheduledSyncManager) scheduleOverdueAccounts() {
	accounts, err := s.syncService.GetAccountsNeedingSync()
	if err != nil {
		s.logger.WithError(err).Error("Failed to get accounts needing sync")
		return
	}

	if len(accounts) == 0 {
		s.logger.Debug("No accounts need syncing at this time")
		return
	}

	s.logger.WithField("count", len(accounts)).Info("Found accounts needing sync")

	// Group accounts by user to avoid duplicate user syncs
	userSyncQueued := make(map[uint]bool)

	for _, account := range accounts {
		if !userSyncQueued[account.UserID] {
			if err := s.worker.QueueUserSync(account.UserID); err != nil {
				s.logger.WithError(err).WithFields(logrus.Fields{
					"user_id":    account.UserID,
					"account_id": account.ID,
				}).Error("Failed to queue user sync")
				continue
			}
			userSyncQueued[account.UserID] = true
		}
	}

	s.logger.WithField("users_queued", len(userSyncQueued)).Info("Queued sync jobs for overdue accounts")
}
