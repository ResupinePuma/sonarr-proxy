package skyhook

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"sonarrproxy/internal/common"
	"time"
)

const (
	SkyhookBaseURL = "https://skyhook.sonarr.tv/v1/tvdb"
	defaultTimeout = 10 * time.Second
)

type SkyhookClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewSkyhookClient() *SkyhookClient {
	return NewSkyhookClientWithHTTPClient(&http.Client{Timeout: defaultTimeout})
}

func NewSkyhookClientWithHTTPClient(httpClient *http.Client) *SkyhookClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}

	return &SkyhookClient{
		httpClient: httpClient,
		baseURL:    SkyhookBaseURL,
	}
}

func (c *SkyhookClient) makeRequest(method, requestURL string, out any) error {
	req, err := http.NewRequest(method, requestURL, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("perform request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("skyhook API error: status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	return nil
}

func (c *SkyhookClient) Search(query string) ([]common.Series, error) {
	requestURL := fmt.Sprintf("%s/search/en?term=%s", c.baseURL, neturl.QueryEscape(query))

	var result []common.Series
	if err := c.makeRequest(http.MethodGet, requestURL, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func (c *SkyhookClient) Shows(id int) (*common.Series, error) {
	requestURL := fmt.Sprintf("%s/shows/en/%d", c.baseURL, id)

	var result common.Series
	if err := c.makeRequest(http.MethodGet, requestURL, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
