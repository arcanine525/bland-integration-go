package twilio

import (
	"bytes"
	"context"
	"encoding/base64"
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
	accountSID string
	authToken  string
	addressSID string
	bundleSID  string
	baseURL    string
	httpClient *http.Client
	logger     *slog.Logger
}

func NewClient(accountSID, authToken, addressSID, bundleSID string) *Client {
	return &Client{
		accountSID: accountSID,
		authToken:  authToken,
		addressSID: addressSID,
		bundleSID:  bundleSID,
		baseURL:    "https://api.twilio.com/2010-04-01",
		httpClient: &http.Client{Timeout: 30 * time.Second},
		logger:     slog.Default(),
	}
}

func (c *Client) SearchAvailableNumbers(ctx context.Context, countryCode, areaCode, phoneType string) ([]models.PhoneNumber, error) {
	countryCode = defaultString(countryCode, "AU")
	phoneType = defaultString(phoneType, "Mobile")

	var path string
	switch countryCode {
	case "US", "CA":
		path = fmt.Sprintf("/Accounts/%s/AvailablePhoneNumbers/%s/Local.json", c.accountSID, countryCode)
	default:
		path = fmt.Sprintf("/Accounts/%s/AvailablePhoneNumbers/%s/%s.json", c.accountSID, countryCode, phoneType)
	}

	query := url.Values{}
	if areaCode != "" {
		query.Set("AreaCode", areaCode)
	}
	query.Set("Limit", "10")

	var result models.PhoneNumberListResponse
	if err := c.doRequest(ctx, http.MethodGet, path+"?"+query.Encode(), nil, &result); err != nil {
		return nil, fmt.Errorf("search available numbers: %w", err)
	}

	return result.AvailablePhoneNumbers, nil
}

func (c *Client) PurchasePhoneNumber(ctx context.Context, phoneNumber string) (*models.IncomingPhoneNumberResponse, error) {
	path := fmt.Sprintf("/Accounts/%s/IncomingPhoneNumbers.json", c.accountSID)

	data := url.Values{}
	data.Set("PhoneNumber", phoneNumber)
	if c.addressSID != "" {
		data.Set("AddressSid", c.addressSID)
	}
	if c.bundleSID != "" {
		data.Set("BundleSid", c.bundleSID)
	}

	var result models.IncomingPhoneNumberResponse
	if err := c.doRequest(ctx, http.MethodPost, path, []byte(data.Encode()), &result); err != nil {
		return nil, fmt.Errorf("purchase phone number: %w", err)
	}

	return &result, nil
}

func (c *Client) doRequest(ctx context.Context, method, path string, body []byte, result interface{}) error {
	reqURL := c.baseURL + path

	var reqBody io.Reader
	if body != nil {
		reqBody = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, reqBody)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	auth := base64.StdEncoding.EncodeToString([]byte(c.accountSID + ":" + c.authToken))
	req.Header.Set("Authorization", "Basic "+auth)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	c.logger.Debug("twilio request", "method", method, "url", reqURL)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	c.logger.Debug("twilio response", "status", resp.StatusCode, "body", string(respBody))

	if resp.StatusCode >= 400 {
		return fmt.Errorf("twilio api error: status=%d body=%s", resp.StatusCode, string(respBody))
	}

	if result != nil {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("unmarshal response: %w", err)
		}
	}

	return nil
}

func defaultString(val, def string) string {
	if val == "" {
		return def
	}
	return val
}
