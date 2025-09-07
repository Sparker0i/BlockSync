package config

import "twitter-sync/internal/models"

type PlanLimits struct {
	ConnectedAccounts int
	SyncFrequency     int // minutes
	MonthlyBlocks     int
	Features          []string
}

type Plan struct {
	Name        string
	Tier        models.SubscriptionTier
	PriceID     string
	Price       float64
	Currency    string
	Interval    string
	Limits      PlanLimits
	Description string
}

var SubscriptionPlans = []Plan{
	{
		Name:        "Free",
		Tier:        models.TierFree,
		PriceID:     "free",
		Price:       0,
		Currency:    "usd",
		Interval:    "month",
		Description: "Perfect for getting started with blocklist management",
		Limits: PlanLimits{
			ConnectedAccounts: 2,
			SyncFrequency:     1440, // 24 hours
			MonthlyBlocks:     10,
			Features: []string{
				"Connect up to 2 Twitter accounts",
				"Daily blocklist synchronization", 
				"10 blocks per month (unblocks free)",
				"Basic support",
			},
		},
	},
	{
		Name:        "Pro",
		Tier:        models.TierPro,
		PriceID:     "price_pro_monthly", // Replace with actual Stripe price ID
		Price:       19.99,
		Currency:    "usd",
		Interval:    "month",
		Description: "For active users who need frequent synchronization",
		Limits: PlanLimits{
			ConnectedAccounts: 50,
			SyncFrequency:     60, // 1 hour
			MonthlyBlocks:     5000,
			Features: []string{
				"Connect up to 50 Twitter accounts",
				"Hourly blocklist synchronization",
				"5,000 blocks per month (unblocks free)",
				"Priority email support",
				"Advanced sync settings",
			},
		},
	},
	{
		Name:        "Enterprise",
		Tier:        models.TierEnterprise,
		PriceID:     "price_enterprise_monthly", // Replace with actual Stripe price ID
		Price:       99.99,
		Currency:    "usd",
		Interval:    "month",
		Description: "For organizations with extensive moderation needs",
		Limits: PlanLimits{
			ConnectedAccounts: -1, // Unlimited
			SyncFrequency:     5,  // 5 minutes (near real-time)
			MonthlyBlocks:     50000,
			Features: []string{
				"Unlimited Twitter accounts",
				"Real-time blocklist synchronization",
				"50,000 blocks per month (unblocks free)",
				"Priority phone + email support",
				"Custom sync rules and filters",
				"API access for integrations",
				"Advanced analytics dashboard",
			},
		},
	},
}

// GetPlanByTier returns the plan configuration for a given tier
func GetPlanByTier(tier models.SubscriptionTier) *Plan {
	for _, plan := range SubscriptionPlans {
		if plan.Tier == tier {
			return &plan
		}
	}
	return nil
}

// GetPlanByPriceID returns the plan configuration for a given Stripe price ID
func GetPlanByPriceID(priceID string) *Plan {
	for _, plan := range SubscriptionPlans {
		if plan.PriceID == priceID {
			return &plan
		}
	}
	return nil
}

// ApplyPlanLimits updates a user with the limits from their subscription tier
func ApplyPlanLimits(user *models.User) {
	plan := GetPlanByTier(user.SubscriptionTier)
	if plan == nil {
		// Default to free tier if plan not found
		plan = GetPlanByTier(models.TierFree)
	}
	
	user.ConnectedAccountsLimit = plan.Limits.ConnectedAccounts
	user.SyncFrequencyMinutes = plan.Limits.SyncFrequency
	user.MonthlyBlockLimit = plan.Limits.MonthlyBlocks
}