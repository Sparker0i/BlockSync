package models

import (
	"time"

	"gorm.io/gorm"
)

type SubscriptionTier string

const (
	TierFree       SubscriptionTier = "free"
	TierPro        SubscriptionTier = "pro"
	TierEnterprise SubscriptionTier = "enterprise"
)

type User struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	
	// Subscription
	SubscriptionTier     SubscriptionTier `gorm:"default:'free'" json:"subscription_tier"`
	PaymentProvider      string           `gorm:"default:'stripe'" json:"payment_provider"` // stripe, razorpay
	StripeCustomerID     string           `json:"-"` // Also used for Razorpay customer ID
	SubscriptionID       string           `json:"-"`
	SubscriptionStatus   string           `json:"subscription_status"`
	SubscriptionEndsAt   *time.Time       `json:"subscription_ends_at"`
	PreferredCurrency    string           `gorm:"default:'USD'" json:"preferred_currency"`
	Country              string           `json:"country,omitempty"`
	
	// Limits
	ConnectedAccountsLimit int `gorm:"default:2" json:"connected_accounts_limit"`
	SyncFrequencyMinutes   int `gorm:"default:1440" json:"sync_frequency_minutes"` // 24 hours for free tier
	MonthlyBlockLimit      int `gorm:"default:10" json:"monthly_block_limit"`
	
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	TwitterAccounts []TwitterAccount `gorm:"foreignKey:UserID" json:"twitter_accounts,omitempty"`
}

type TwitterAccount struct {
	ID              uint   `gorm:"primarykey" json:"id"`
	UserID          uint   `gorm:"not null" json:"user_id"`
	TwitterID       string `gorm:"uniqueIndex;not null" json:"twitter_id"`
	Username        string `gorm:"not null" json:"username"`
	DisplayName     string `json:"display_name"`
	ProfileImageURL string `json:"profile_image_url"`
	
	// OAuth tokens
	AccessToken  string `gorm:"not null" json:"-"`
	RefreshToken string `json:"-"`
	TokenExpiry  *time.Time `json:"-"`
	
	// Sync settings
	IsSourceAccount  bool      `gorm:"default:false" json:"is_source_account"`
	LastSyncAt       *time.Time `json:"last_sync_at"`
	SyncEnabled      bool      `gorm:"default:true" json:"sync_enabled"`
	
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	User           User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	BlockedUsers   []BlockedUser  `gorm:"foreignKey:TwitterAccountID" json:"blocked_users,omitempty"`
	SyncJobs       []SyncJob      `gorm:"foreignKey:TwitterAccountID" json:"sync_jobs,omitempty"`
}

type BlockedUser struct {
	ID               uint   `gorm:"primarykey" json:"id"`
	TwitterAccountID uint   `gorm:"not null" json:"twitter_account_id"`
	BlockedTwitterID string `gorm:"not null" json:"blocked_twitter_id"`
	BlockedUsername  string `json:"blocked_username"`
	BlockedAt        time.Time `json:"blocked_at"`
	
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	TwitterAccount TwitterAccount `gorm:"foreignKey:TwitterAccountID" json:"twitter_account,omitempty"`
}

type SyncJobStatus string

const (
	SyncJobPending    SyncJobStatus = "pending"
	SyncJobProcessing SyncJobStatus = "processing"
	SyncJobCompleted  SyncJobStatus = "completed"
	SyncJobFailed     SyncJobStatus = "failed"
)

type SyncJob struct {
	ID               uint          `gorm:"primarykey" json:"id"`
	UserID           uint          `gorm:"not null" json:"user_id"`
	TwitterAccountID uint          `gorm:"not null" json:"twitter_account_id"`
	Status           SyncJobStatus `gorm:"default:'pending'" json:"status"`
	
	// Job details
	BlocksAdded   int    `json:"blocks_added"`
	BlocksRemoved int    `json:"blocks_removed"`
	ErrorMessage  string `json:"error_message,omitempty"`
	
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	User           User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	TwitterAccount TwitterAccount `gorm:"foreignKey:TwitterAccountID" json:"twitter_account,omitempty"`
}

type MonthlyUsage struct {
	ID       uint `gorm:"primarykey" json:"id"`
	UserID   uint `gorm:"not null" json:"user_id"`
	Year     int  `gorm:"not null" json:"year"`
	Month    int  `gorm:"not null" json:"month"`
	
	// Usage counters
	BlocksAdded   int `gorm:"default:0" json:"blocks_added"`
	BlocksRemoved int `gorm:"default:0" json:"blocks_removed"`
	
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// Table names
func (User) TableName() string {
	return "users"
}

func (TwitterAccount) TableName() string {
	return "twitter_accounts"
}

func (BlockedUser) TableName() string {
	return "blocked_users"
}

func (SyncJob) TableName() string {
	return "sync_jobs"
}

func (MonthlyUsage) TableName() string {
	return "monthly_usage"
}

// Helper methods
func (u *User) CanConnectMoreAccounts() bool {
	return len(u.TwitterAccounts) < u.ConnectedAccountsLimit
}

func (u *User) GetSyncFrequency() time.Duration {
	return time.Duration(u.SyncFrequencyMinutes) * time.Minute
}

func (u *User) IsSubscribed() bool {
	return u.SubscriptionTier != TierFree && u.SubscriptionStatus == "active"
}

func (ta *TwitterAccount) NeedsSyncRefresh() bool {
	return ta.TokenExpiry != nil && time.Now().After(*ta.TokenExpiry)
}

// MonthlyUsage helper methods
func (u *User) GetMonthlyBlockLimit() int {
	return u.MonthlyBlockLimit
}

func (mu *MonthlyUsage) TotalBlocks() int {
	// Only BlocksAdded count toward the limit, unblocks are free
	return mu.BlocksAdded
}

func (mu *MonthlyUsage) TotalOperations() int {
	// For statistics, show total operations
	return mu.BlocksAdded + mu.BlocksRemoved
}

func (mu *MonthlyUsage) HasReachedLimit(limit int) bool {
	return mu.BlocksAdded >= limit
}

func (mu *MonthlyUsage) CanAddBlocks(count int, limit int) bool {
	return (mu.BlocksAdded + count) <= limit
}