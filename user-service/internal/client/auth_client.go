package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// AuthUser represents the user data returned by the auth service.
type AuthUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// AuthClient is an HTTP client for communicating with the auth-service.
type AuthClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewAuthClient creates a new AuthClient.
func NewAuthClient(baseURL string) *AuthClient {
	return &AuthClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetUser fetches a user from the auth-service by ID.
func (c *AuthClient) GetUser(userID string) (*AuthUser, error) {
	url := fmt.Sprintf("%s/api/auth/users/%s", c.baseURL, userID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("auth-client: failed to build request: %w", err)
	}
	req.Header.Set("X-Forwarded-By", "al-mizan-user-service")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("auth-client: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("auth-client: unexpected status %d", resp.StatusCode)
	}

	var user AuthUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("auth-client: failed to decode response: %w", err)
	}
	return &user, nil
}

// HealthCheck pings the auth-service to verify connectivity.
func (c *AuthClient) HealthCheck() error {
	url := fmt.Sprintf("%s/api/auth/health", c.baseURL)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("auth-client: health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("auth-client: health check returned status %d", resp.StatusCode)
	}
	return nil
}
