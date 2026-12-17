// client.go: MangaDex API Client

package mangadex

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
}

type DeliveryResponse struct {
	Result  string `json:"result"`
	BaseURL string `json:"baseUrl"`
	Chapter struct {
		Hash      string   `json:"hash"`
		Data      []string `json:"data"`
		DataSaver []string `json:"dataSaver"`
	} `json:"chapter"`
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: "https://api.mangadex.org",
	}
}

// GetChapterPages fetches the image URLs for a specific chapter ID
func (c *Client) GetChapterPages(chapterID string) ([]string, error) {
	// Call /at-home/server/{id}
	url := fmt.Sprintf("%s/at-home/server/%s", c.baseURL, chapterID)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch chapter info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mangadex api returned status: %d", resp.StatusCode)
	}

	var data DeliveryResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if data.BaseURL == "" {
		return nil, fmt.Errorf("empty base url from mangadex")
	}

	// Construct image URLs
	var imageUrls []string
	for _, filename := range data.Chapter.Data {
		// Format: {baseUrl}/data/{hash}/{filename}
		imageUrl := fmt.Sprintf("%s/data/%s/%s", data.BaseURL, data.Chapter.Hash, filename)
		imageUrls = append(imageUrls, imageUrl)
	}

	return imageUrls, nil
}

// ExtractChapterID extracts the UUID from a Mangadex URL (or returns input if it's already an ID)
func ExtractChapterID(input string) string {
	// Example input: https://mangadex.org/chapter/68e22896-1c86-45ef-97b7-585a9df66857
	// Example input: 68e22896-1c86-45ef-97b7-585a9df66857

	// Simple check for UUID length (36 chars)
	if len(input) == 36 && !strings.Contains(input, "/") {
		return input
	}

	parts := strings.Split(input, "/")
	// If it ends with a UUID, take the last part
	if len(parts) > 0 {
		lastPart := parts[len(parts)-1]
		if len(lastPart) == 36 {
			return lastPart
		}
		// Sometimes URLs might have extra stuff? e.g. /chapter/ID/1
		// For now, let's look for "chapter" segment and take the next one
		for i, part := range parts {
			if part == "chapter" && i+1 < len(parts) {
				return parts[i+1]
			}
		}
	}

	return ""
}
