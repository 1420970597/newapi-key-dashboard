package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/newapi-key-dashboard/dashboard/backend/model"
)

// NewAPIClient handles communication with New-API server
type NewAPIClient struct {
	BaseURL      string
	Username     string
	Password     string
	httpClient   *http.Client
	accessToken  string
	userId       int
	tokenExpiry  time.Time
	mu           sync.RWMutex
}

// NewClient creates a new New-API client
func NewClient(baseURL, username, password string) *NewAPIClient {
	jar, _ := cookiejar.New(nil)
	return &NewAPIClient{
		BaseURL:  baseURL,
		Username: username,
		Password: password,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Jar:     jar,
		},
	}
}

// EnsureAuth ensures the client is authenticated
func (c *NewAPIClient) EnsureAuth() error {
	c.mu.RLock()
	if c.accessToken != "" && time.Now().Before(c.tokenExpiry) {
		c.mu.RUnlock()
		return nil
	}
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	// Double-check after acquiring write lock
	if c.accessToken != "" && time.Now().Before(c.tokenExpiry) {
		return nil
	}

	// Step 1: Login to get session cookie
	loginReq := model.NewAPILoginRequest{
		Username: c.Username,
		Password: c.Password,
	}

	loginData, err := json.Marshal(loginReq)
	if err != nil {
		return fmt.Errorf("failed to marshal login request: %w", err)
	}

	req, err := http.NewRequest("POST", c.BaseURL+"/api/user/login", bytes.NewBuffer(loginData))
	if err != nil {
		return fmt.Errorf("failed to create login request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	var loginResp model.NewAPILoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return fmt.Errorf("failed to decode login response: %w", err)
	}

	if !loginResp.Success {
		return fmt.Errorf("login failed: %s", loginResp.Message)
	}

	c.userId = loginResp.Data.ID

	// Step 2: Get access token using the session cookie
	req, err = http.NewRequest("GET", c.BaseURL+"/api/user/token", nil)
	if err != nil {
		return fmt.Errorf("failed to create token request: %w", err)
	}
	req.Header.Set("New-Api-User", strconv.Itoa(c.userId))

	resp, err = c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()

	var tokenResp model.NewAPITokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("failed to decode token response: %w", err)
	}

	if !tokenResp.Success {
		return fmt.Errorf("failed to get access token: %s", tokenResp.Message)
	}

	c.accessToken = tokenResp.Data
	c.tokenExpiry = time.Now().Add(23 * time.Hour) // Token valid for ~24 hours

	return nil
}

// GetLogs fetches logs for a specific group and time range
func (c *NewAPIClient) GetLogs(group string, startTime, endTime int64) ([]model.NewAPILog, error) {
	if err := c.EnsureAuth(); err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	c.mu.RLock()
	token := c.accessToken
	userID := c.userId
	c.mu.RUnlock()

	// Build query parameters
	params := url.Values{}
	params.Set("group", group)
	params.Set("type", "2") // Type 2 = consumption logs
	params.Set("start_timestamp", strconv.FormatInt(startTime, 10))
	params.Set("end_timestamp", strconv.FormatInt(endTime, 10))
	params.Set("page", "1")
	params.Set("page_size", "10000") // Large page size to get all logs

	reqURL := fmt.Sprintf("%s/api/log/?%s", c.BaseURL, params.Encode())

	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create logs request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("New-Api-User", strconv.Itoa(userID))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("logs request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var logsResp model.NewAPILogsResponse
	if err := json.Unmarshal(body, &logsResp); err != nil {
		return nil, fmt.Errorf("failed to decode logs response: %w", err)
	}

	if !logsResp.Success {
		return nil, fmt.Errorf("failed to get logs: %s", logsResp.Message)
	}

	return logsResp.Data.Items, nil
}
