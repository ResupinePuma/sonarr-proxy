package tvdb

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	TVDBBaseURL    = "https://api4.thetvdb.com/v4"
	defaultTimeout = 10 * time.Second
)

type TVDBLoginRequest struct {
	APIKey string `json:"apikey"`
}

type TVDBLoginResponse struct {
	Data struct {
		Token string `json:"token"`
	} `json:"data"`
}

type TVDBClient struct {
	apiKey     string
	token      string
	httpClient *http.Client
	baseURL    string
	mu         sync.Mutex
}

func NewTVDBClient(apiKey string) *TVDBClient {
	return NewTVDBClientWithHTTPClient(apiKey, &http.Client{Timeout: defaultTimeout})
}

func NewTVDBClientWithHTTPClient(apiKey string, httpClient *http.Client) *TVDBClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}

	return &TVDBClient{
		apiKey:     apiKey,
		httpClient: httpClient,
		baseURL:    TVDBBaseURL,
	}
}

func (c *TVDBClient) authenticate() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.token != "" {
		return nil
	}

	return c.authenticateLocked()
}

func (c *TVDBClient) refreshToken() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.authenticateLocked()
}

func (c *TVDBClient) authenticateLocked() error {
	payload, err := json.Marshal(TVDBLoginRequest{APIKey: c.apiKey})
	if err != nil {
		return fmt.Errorf("marshal auth request: %w", err)
	}

	resp, err := c.httpClient.Post(c.baseURL+"/login", "application/json", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("authenticate request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("auth failed: status %d", resp.StatusCode)
	}

	var result TVDBLoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode auth response: %w", err)
	}

	c.token = result.Data.Token
	return nil
}

func (c *TVDBClient) makeRequest(method, requestURL string, out any) error {
	if err := c.authenticate(); err != nil {
		return err
	}

	resp, err := c.doRequest(method, requestURL, c.token)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		if err := c.refreshToken(); err != nil {
			return err
		}

		resp.Body.Close()

		resp, err = c.doRequest(method, requestURL, c.token)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("tvdb API error: status %d", resp.StatusCode)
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

func (c *TVDBClient) doRequest(method, requestURL, token string) (*http.Response, error) {
	req, err := http.NewRequest(method, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("perform request: %w", err)
	}

	return resp, nil
}

func (c *TVDBClient) GetExtendedInfoByID(id int) (*TVDBSeriesExtended, error) {
	requestURL := fmt.Sprintf("%s/series/%d/extended?meta=translations&short=true", c.baseURL, id)

	var response TVDBSeriesExtendedResponse
	if err := c.makeRequest(http.MethodGet, requestURL, &response); err != nil {
		return nil, err
	}

	return &response.Data, nil
}

func (c *TVDBClient) SearchByQuery(query string) ([]TVDBSeriesBase, error) {
	requestURL := fmt.Sprintf("%s/search?query=%s&type=series", c.baseURL, url.QueryEscape(query))

	var response TVDBSearchResponse
	if err := c.makeRequest(http.MethodGet, requestURL, &response); err != nil {
		return nil, err
	}

	return response.Data, nil
}

func (c *TVDBClient) GetEpisodes(id int) ([]TVDBEpisode, error) {
	requestURL := fmt.Sprintf("%s/series/%d/extended", c.baseURL, id)

	var response TVDBSeriesExtendedResponse
	if err := c.makeRequest(http.MethodGet, requestURL, &response); err != nil {
		return nil, err
	}

	return response.Data.Episodes, nil
}
