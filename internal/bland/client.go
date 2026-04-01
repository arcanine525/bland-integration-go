package bland

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/supportr-ai/bland-integration-go/internal/models"
)

type Client struct {
	apiKey       string
	encryptedKey string
	baseURL      string
	httpClient   *http.Client
	logger       *slog.Logger
}

func NewClient(apiKey, encryptedKey, baseURL string, timeout time.Duration) *Client {
	if baseURL == "" {
		baseURL = "https://api.bland.ai/v1"
	}
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &Client{
		apiKey:       apiKey,
		encryptedKey: encryptedKey,
		baseURL:      baseURL,
		httpClient:   &http.Client{Timeout: timeout},
		logger:       slog.Default(),
	}
}

func (c *Client) InsertBYOCNumber(ctx context.Context, numbers []string) (*models.BYOCInsertResponse, error) {
	path := "/inbound/insert"

	reqBody := models.BYOCInsertRequest{Numbers: numbers}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	var result models.BYOCInsertResponse
	if err := c.doRequest(ctx, http.MethodPost, path, body, &result, true); err != nil {
		return nil, fmt.Errorf("insert byoc number: %w", err)
	}

	return &result, nil
}

func (c *Client) IntegratePhoneNumber(ctx context.Context, phoneNumber string, config *models.InboundIntegrationRequest) (*models.InboundIntegrationResponse, error) {
	path := "/inbound/" + url.PathEscape(phoneNumber)

	body, err := json.Marshal(config)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	var result models.InboundIntegrationResponse
	if err := c.doRequest(ctx, http.MethodPost, path, body, &result, true); err != nil {
		return nil, fmt.Errorf("integrate phone number: %w", err)
	}

	return &result, nil
}

func (c *Client) GetPhoneNumberConfig(ctx context.Context, phoneNumber string) (*models.PhoneNumberConfig, error) {
	path := "/inbound/" + url.PathEscape(phoneNumber)

	var result models.PhoneNumberConfig
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &result, false); err != nil {
		return nil, fmt.Errorf("get phone number config: %w", err)
	}

	return &result, nil
}

func (c *Client) UpdatePhoneNumberConfig(ctx context.Context, phoneNumber string, updates map[string]interface{}) (*models.InboundIntegrationResponse, error) {
	path := "/inbound/" + url.PathEscape(phoneNumber)

	body, err := json.Marshal(updates)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	var result models.InboundIntegrationResponse
	if err := c.doRequest(ctx, http.MethodPost, path, body, &result, true); err != nil {
		return nil, fmt.Errorf("update phone number config: %w", err)
	}

	return &result, nil
}

func (c *Client) DownloadRecording(ctx context.Context, callID string) ([]byte, error) {
	path := "/recordings/" + callID

	reqURL := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", c.apiKey)

	c.logger.Debug("bland request", "method", http.MethodGet, "url", reqURL)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("bland api error: status=%d body=%s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

func (c *Client) doRequest(ctx context.Context, method, path string, body []byte, result interface{}, withEncryptedKey bool) error {
	reqURL := c.baseURL + path

	var reqBody io.Reader
	if body != nil {
		reqBody = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, reqBody)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	if withEncryptedKey {
		req.Header.Set("encrypted_key", c.encryptedKey)
	}

	c.logger.Info("bland request", "method", method, "url", reqURL, "body", string(body))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	c.logger.Info("bland response", "status", resp.StatusCode, "body", string(respBody))

	if resp.StatusCode >= 400 {
		return fmt.Errorf("bland api error: status=%d body=%s", resp.StatusCode, string(respBody))
	}

	if result != nil {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("unmarshal response: %w", err)
		}
	}

	return nil
}
