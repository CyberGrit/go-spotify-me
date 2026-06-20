package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/CyberGrit/go-spotify-me/internal/auth"
)

type SpotifyClient interface {
	GetTopArtists(timeRange string) (APIResponse, error)
	GetTopSongs(timeRange string) (APIResponse, error)
	GetMe() (Me, error)
	GetArtistsPage(url string) (APIResponse, error)
	GetSongsPage(url string) (APIResponse, error)
}

type DefaultSpotifyClient struct{}

func (c *DefaultSpotifyClient) GetTopArtists(timeRange string) (APIResponse, error) {
	url := fmt.Sprintf("https://api.spotify.com/v1/me/top/artists?time_range=%s", timeRange)
	return c.GetArtistsPage(url)
}

func (c *DefaultSpotifyClient) GetTopSongs(timeRange string) (APIResponse, error) {
	url := fmt.Sprintf("https://api.spotify.com/v1/me/top/tracks?time_range=%s", timeRange)
	return c.GetSongsPage(url)
}

func (c *DefaultSpotifyClient) GetMe() (Me, error) {
	token, _ := auth.GetValidAccessToken()
	response, err := c.makeAPIRequest(token, "https://api.spotify.com/v1/me")
	if err != nil {
		return Me{}, err
	}

	country, _ := response["country"].(string)
	displayName, _ := response["display_name"].(string)
	email, _ := response["email"].(string)
	product, _ := response["product"].(string)
	externalURLs, _ := response["external_urls"].(map[string]interface{})
	profileURL, _ := externalURLs["spotify"].(string)

	return Me{
		Country:     country,
		DisplayName: displayName,
		Email:       email,
		Product:     product,
		ProfileURL:  profileURL,
	}, nil
}

func (c *DefaultSpotifyClient) GetArtistsPage(url string) (APIResponse, error) {
	token, _ := auth.GetValidAccessToken()
	response, err := c.makeAPIRequest(token, url)
	if err != nil {
		return APIResponse{}, err
	}

	artists := parseArtists(response)
	next, _ := response["next"].(string)
	prev, _ := response["previous"].(string)

	return APIResponse{
		Artists: artists,
		Next:    next,
		Prev:    prev,
	}, nil
}

func (c *DefaultSpotifyClient) GetSongsPage(url string) (APIResponse, error) {
	token, _ := auth.GetValidAccessToken()
	response, err := c.makeAPIRequest(token, url)
	if err != nil {
		return APIResponse{}, err
	}

	songs := parseSongs(response)
	next, _ := response["next"].(string)
	prev, _ := response["previous"].(string)

	return APIResponse{
		Songs: songs,
		Next:  next,
		Prev:  prev,
	}, nil
}

func (c *DefaultSpotifyClient) makeAPIRequest(token string, url string) (map[string]interface{}, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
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

var Client SpotifyClient = &DefaultSpotifyClient{}
