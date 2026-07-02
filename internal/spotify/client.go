package spotify

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

// SpotifyClient defines the interface for making Spotify API requests
type SpotifyClient interface {
	MakeAPIRequest(token string, url string) (map[string]interface{}, error)
}

// client is the concrete implementation of SpotifyClient
type client struct {
	httpClient *http.Client
}

// NewClient creates a new SpotifyClient
func NewClient() SpotifyClient {
	return &client{
		httpClient: &http.Client{},
	}
}

// MakeAPIRequest makes a GET request to the Spotify API and returns the response or an error
func (c *client) MakeAPIRequest(token string, url string) (map[string]interface{}, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make API request: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("Error closing response body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API request failed with status code %d: %s", resp.StatusCode, string(body))
	}

	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to parse API response: %w", err)
	}

	return response, nil
}
