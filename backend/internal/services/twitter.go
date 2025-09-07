package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"twitter-sync/internal/config"
	"twitter-sync/internal/models"

	"golang.org/x/oauth2"
)

type TwitterService struct {
	config *oauth2.Config
	client *http.Client
}

type TwitterUser struct {
	ID              string `json:"id"`
	Username        string `json:"username"`
	Name            string `json:"name"`
	ProfileImageURL string `json:"profile_image_url"`
}

type TwitterUserResponse struct {
	Data TwitterUser `json:"data"`
}

type TwitterBlockedUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type TwitterBlockedUsersResponse struct {
	Data []TwitterBlockedUser `json:"data"`
	Meta struct {
		NextToken string `json:"next_token"`
	} `json:"meta"`
}

func NewTwitterService(cfg *config.Config) *TwitterService {
	oauth2Config := &oauth2.Config{
		ClientID:     cfg.TwitterClientID,
		ClientSecret: cfg.TwitterClientSecret,
		RedirectURL:  cfg.TwitterRedirectURL,
		Scopes: []string{
			"tweet.read",
			"users.read",
			"block.read",
			"block.write",
		},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://twitter.com/i/oauth2/authorize",
			TokenURL: "https://api.twitter.com/2/oauth2/token",
		},
	}

	return &TwitterService{
		config: oauth2Config,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func (t *TwitterService) GetAuthURL(state string) string {
	return t.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

func (t *TwitterService) ExchangeCode(code string) (*oauth2.Token, error) {
	ctx := context.Background()
	return t.config.Exchange(ctx, code)
}

func (t *TwitterService) RefreshToken(refreshToken string) (*oauth2.Token, error) {
	ctx := context.Background()
	token := &oauth2.Token{
		RefreshToken: refreshToken,
	}
	return t.config.TokenSource(ctx, token).Token()
}

func (t *TwitterService) GetUser(token *oauth2.Token) (*TwitterUser, error) {
	client := t.config.Client(context.Background(), token)
	
	resp, err := client.Get("https://api.twitter.com/2/users/me?user.fields=profile_image_url")
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("twitter API error: %s", string(body))
	}

	var userResp TwitterUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&userResp); err != nil {
		return nil, fmt.Errorf("failed to decode user response: %w", err)
	}

	return &userResp.Data, nil
}

func (t *TwitterService) GetBlockedUsers(account *models.TwitterAccount) ([]TwitterBlockedUser, error) {
	token := &oauth2.Token{
		AccessToken:  account.AccessToken,
		RefreshToken: account.RefreshToken,
	}
	if account.TokenExpiry != nil {
		token.Expiry = *account.TokenExpiry
	}

	client := t.config.Client(context.Background(), token)
	
	var allBlockedUsers []TwitterBlockedUser
	nextToken := ""

	for {
		url := fmt.Sprintf("https://api.twitter.com/2/users/%s/blocking", account.TwitterID)
		if nextToken != "" {
			url += "?pagination_token=" + nextToken
		}

		resp, err := client.Get(url)
		if err != nil {
			return nil, fmt.Errorf("failed to get blocked users: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("twitter API error: %s", string(body))
		}

		var blockedResp TwitterBlockedUsersResponse
		if err := json.NewDecoder(resp.Body).Decode(&blockedResp); err != nil {
			return nil, fmt.Errorf("failed to decode blocked users response: %w", err)
		}

		allBlockedUsers = append(allBlockedUsers, blockedResp.Data...)

		if blockedResp.Meta.NextToken == "" {
			break
		}
		nextToken = blockedResp.Meta.NextToken
	}

	return allBlockedUsers, nil
}

func (t *TwitterService) BlockUser(account *models.TwitterAccount, userID string) error {
	token := &oauth2.Token{
		AccessToken:  account.AccessToken,
		RefreshToken: account.RefreshToken,
	}
	if account.TokenExpiry != nil {
		token.Expiry = *account.TokenExpiry
	}

	client := t.config.Client(context.Background(), token)
	
	requestBody := map[string]string{
		"target_user_id": userID,
	}
	
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	url := fmt.Sprintf("https://api.twitter.com/2/users/%s/blocking", account.TwitterID)
	req, err := http.NewRequest("POST", url, strings.NewReader(string(jsonBody)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to block user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("twitter API error: %s", string(body))
	}

	return nil
}

func (t *TwitterService) UnblockUser(account *models.TwitterAccount, userID string) error {
	token := &oauth2.Token{
		AccessToken:  account.AccessToken,
		RefreshToken: account.RefreshToken,
	}
	if account.TokenExpiry != nil {
		token.Expiry = *account.TokenExpiry
	}

	client := t.config.Client(context.Background(), token)
	
	url := fmt.Sprintf("https://api.twitter.com/2/users/%s/blocking/%s", account.TwitterID, userID)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to unblock user: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("twitter API error: %s", string(body))
	}

	return nil
}

func (t *TwitterService) BulkBlockUsers(account *models.TwitterAccount, userIDs []string) error {
	// Twitter API doesn't support bulk operations, so we need to do them one by one
	// with rate limiting consideration
	for _, userID := range userIDs {
		if err := t.BlockUser(account, userID); err != nil {
			return fmt.Errorf("failed to block user %s: %w", userID, err)
		}
		// Add delay to respect rate limits (Twitter allows 300 requests per 15 minutes for blocks)
		time.Sleep(3 * time.Second)
	}
	return nil
}

func (t *TwitterService) BulkUnblockUsers(account *models.TwitterAccount, userIDs []string) error {
	for _, userID := range userIDs {
		if err := t.UnblockUser(account, userID); err != nil {
			return fmt.Errorf("failed to unblock user %s: %w", userID, err)
		}
		// Add delay to respect rate limits
		time.Sleep(3 * time.Second)
	}
	return nil
}

// ValidateToken checks if the token is valid by making a test API call
func (t *TwitterService) ValidateToken(token *oauth2.Token) error {
	client := t.config.Client(context.Background(), token)
	
	resp, err := client.Get("https://api.twitter.com/2/users/me")
	if err != nil {
		return fmt.Errorf("failed to validate token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token validation failed with status: %d", resp.StatusCode)
	}

	return nil
}