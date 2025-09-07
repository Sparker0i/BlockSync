package database

import (
	"fmt"
	"time"

	"twitter-sync/internal/config"
	"twitter-sync/internal/models"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Database struct {
	DB *gorm.DB
}

func New(cfg *config.Config) (*Database, error) {
	logLevel := logger.Silent
	if cfg.GinMode == "debug" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL()), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	// Configure connection pool
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	database := &Database{DB: db}

	// Run auto-migrations
	if err := database.AutoMigrate(); err != nil {
		return nil, fmt.Errorf("failed to run auto-migrations: %w", err)
	}

	logrus.Info("Database connected successfully")
	return database, nil
}

func (d *Database) AutoMigrate() error {
	return d.DB.AutoMigrate(
		&models.User{},
		&models.TwitterAccount{},
		&models.BlockedUser{},
		&models.SyncJob{},
	)
}

func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// User operations
func (d *Database) CreateUser(user *models.User) error {
	return d.DB.Create(user).Error
}

func (d *Database) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := d.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *Database) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := d.DB.Preload("TwitterAccounts").First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (d *Database) UpdateUser(user *models.User) error {
	return d.DB.Save(user).Error
}

// Twitter Account operations
func (d *Database) CreateTwitterAccount(account *models.TwitterAccount) error {
	return d.DB.Create(account).Error
}

func (d *Database) GetTwitterAccountByID(id uint) (*models.TwitterAccount, error) {
	var account models.TwitterAccount
	err := d.DB.Preload("User").First(&account, id).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (d *Database) GetTwitterAccountByTwitterID(twitterID string) (*models.TwitterAccount, error) {
	var account models.TwitterAccount
	err := d.DB.Where("twitter_id = ?", twitterID).First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (d *Database) GetTwitterAccountsByUserID(userID uint) ([]models.TwitterAccount, error) {
	var accounts []models.TwitterAccount
	err := d.DB.Where("user_id = ?", userID).Find(&accounts).Error
	return accounts, err
}

func (d *Database) UpdateTwitterAccount(account *models.TwitterAccount) error {
	return d.DB.Save(account).Error
}

func (d *Database) DeleteTwitterAccount(id uint) error {
	return d.DB.Delete(&models.TwitterAccount{}, id).Error
}

// Blocked User operations
func (d *Database) CreateBlockedUser(blockedUser *models.BlockedUser) error {
	return d.DB.Create(blockedUser).Error
}

func (d *Database) GetBlockedUsersByAccountID(accountID uint) ([]models.BlockedUser, error) {
	var blockedUsers []models.BlockedUser
	err := d.DB.Where("twitter_account_id = ?", accountID).Find(&blockedUsers).Error
	return blockedUsers, err
}

func (d *Database) DeleteBlockedUser(accountID uint, blockedTwitterID string) error {
	return d.DB.Where("twitter_account_id = ? AND blocked_twitter_id = ?", accountID, blockedTwitterID).Delete(&models.BlockedUser{}).Error
}

func (d *Database) BulkCreateBlockedUsers(blockedUsers []models.BlockedUser) error {
	if len(blockedUsers) == 0 {
		return nil
	}
	return d.DB.CreateInBatches(blockedUsers, 100).Error
}

func (d *Database) BulkDeleteBlockedUsers(accountID uint, blockedTwitterIDs []string) error {
	if len(blockedTwitterIDs) == 0 {
		return nil
	}
	return d.DB.Where("twitter_account_id = ? AND blocked_twitter_id IN ?", accountID, blockedTwitterIDs).Delete(&models.BlockedUser{}).Error
}

// Sync Job operations
func (d *Database) CreateSyncJob(job *models.SyncJob) error {
	return d.DB.Create(job).Error
}

func (d *Database) GetSyncJobByID(id uint) (*models.SyncJob, error) {
	var job models.SyncJob
	err := d.DB.Preload("User").Preload("TwitterAccount").First(&job, id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (d *Database) GetSyncJobsByUserID(userID uint, limit, offset int) ([]models.SyncJob, error) {
	var jobs []models.SyncJob
	err := d.DB.Where("user_id = ?", userID).
		Preload("TwitterAccount").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&jobs).Error
	return jobs, err
}

func (d *Database) UpdateSyncJob(job *models.SyncJob) error {
	return d.DB.Save(job).Error
}

func (d *Database) GetPendingSyncJobs(limit int) ([]models.SyncJob, error) {
	var jobs []models.SyncJob
	err := d.DB.Where("status = ?", models.SyncJobPending).
		Preload("User").
		Preload("TwitterAccount").
		Order("created_at ASC").
		Limit(limit).
		Find(&jobs).Error
	return jobs, err
}

func (d *Database) GetAccountsNeedingSync() ([]models.TwitterAccount, error) {
	var accounts []models.TwitterAccount
	
	// Get accounts that haven't been synced recently based on user's sync frequency
	subQuery := d.DB.Model(&models.User{}).Select("sync_frequency_minutes").Where("id = twitter_accounts.user_id")
	
	err := d.DB.Preload("User").
		Where("sync_enabled = ? AND (last_sync_at IS NULL OR last_sync_at < NOW() - INTERVAL '1 minute' * (?))", true, subQuery).
		Find(&accounts).Error
	
	return accounts, err
}