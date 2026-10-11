package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client manages WhatsApp instances through the Evolution API.
type Client interface {
	CreateInstanceAndGetQR(ctx context.Context, instanceName string) (string, error)
	SendTextMessage(ctx context.Context, instanceName string, toPhone string, message string) error
}

// EvolutionClient is a Client backed by the Evolution API.
type EvolutionClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type createInstanceRequest struct {
	InstanceName string `json:"instanceName"`
	Qrcode       bool   `json:"qrcode"`
	Integration  string `json:"integration"`
}

type sendTextRequest struct {
	Number string `json:"number"`
	Text   string `json:"text"`
	Delay  int    `json:"delay"`
}

type qrCodeResponse struct {
	Code   string `json:"code"`
	Base64 string `json:"base64"`
}

// New builds an EvolutionClient using the provided URL and API key.
// It uses a 30s HTTP timeout to accommodate Evolution's ~5s QR wait.
func New(baseURL, apiKey string) (*EvolutionClient, error) {
	if baseURL == "" {
		return nil, errors.New("evolution base URL is required")
	}
	if apiKey == "" {
		return nil, errors.New("evolution API key is required")
	}
	return NewWithHTTPClient(baseURL, apiKey, &http.Client{
		Timeout: 30 * time.Second,
	})
}

// NewWithHTTPClient builds an EvolutionClient with a custom HTTP client.
func NewWithHTTPClient(baseURL, apiKey string, httpClient *http.Client) (*EvolutionClient, error) {
	if baseURL == "" {
		return nil, errors.New("evolution base URL is required")
	}
	if apiKey == "" {
		return nil, errors.New("evolution API key is required")
	}
	if httpClient == nil {
		return nil, errors.New("HTTP client is required")
	}
	return &EvolutionClient{
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: httpClient,
	}, nil
}

// SendTextMessage sends a plain text message through an existing Evolution API
// instance. The toPhone value should contain only digits in international format
// (e.g. "5511999999999").
func (c *EvolutionClient) SendTextMessage(ctx context.Context, instanceName string, toPhone string, message string) error {
	if instanceName == "" {
		return errors.New("instance name is required")
	}
	if toPhone == "" {
		return errors.New("recipient phone is required")
	}
	if message == "" {
		return errors.New("message text is required")
	}

	payload := sendTextRequest{
		Number: toPhone,
		Text:   message,
		Delay:  1200,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	u := c.baseURL + "/message/sendText/" + url.PathEscape(instanceName)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return &apiError{status: resp.StatusCode, body: string(respBody)}
	}

	return nil
}

// CreateInstanceAndGetQR creates a Baileys instance and returns the QR code
// as a base64 string. If the instance already exists or the create response
// does not contain a QR code, it falls back to GET /instance/connect/{name}.
func (c *EvolutionClient) CreateInstanceAndGetQR(ctx context.Context, instanceName string) (string, error) {
	qr, status, err := c.createInstance(ctx, instanceName)
	if err == nil && qr != "" {
		return qr, nil
	}
	if err != nil {
		apiErr, ok := err.(*apiError)
		if !ok || !shouldFetchConnectInstead(status, apiErr.body) {
			return "", fmt.Errorf("evolution create instance failed: %w", err)
		}
	}

	// Either the create succeeded without a QR or the instance already exists.
	qr, _, err = c.connectInstance(ctx, instanceName)
	if err != nil {
		return "", fmt.Errorf("evolution connect instance failed: %w", err)
	}
	if qr == "" {
		return "", errors.New("evolution did not return a QR code")
	}
	return qr, nil
}

func (c *EvolutionClient) createInstance(ctx context.Context, instanceName string) (string, int, error) {
	payload := createInstanceRequest{
		InstanceName: instanceName,
		Qrcode:       true,
		Integration:  "WHATSAPP-BAILEYS",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", 0, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/instance/create", bytes.NewReader(body))
	if err != nil {
		return "", 0, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", resp.StatusCode, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", resp.StatusCode, &apiError{status: resp.StatusCode, body: string(respBody)}
	}

	return extractQR(respBody), resp.StatusCode, nil
}

func (c *EvolutionClient) connectInstance(ctx context.Context, instanceName string) (string, int, error) {
	u := c.baseURL + "/instance/connect/" + url.PathEscape(instanceName)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", 0, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("apikey", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", resp.StatusCode, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", resp.StatusCode, &apiError{status: resp.StatusCode, body: string(respBody)}
	}

	return extractQR(respBody), resp.StatusCode, nil
}

func shouldFetchConnectInstead(status int, body string) bool {
	if status == http.StatusForbidden || status == http.StatusConflict {
		return true
	}
	if status == http.StatusBadRequest {
		lower := strings.ToLower(body)
		return strings.Contains(lower, "already exists") || strings.Contains(lower, "already created")
	}
	return false
}

func extractQR(data []byte) string {
	var nested struct {
		Qrcode qrCodeResponse `json:"qrcode"`
	}
	if err := json.Unmarshal(data, &nested); err == nil && nested.Qrcode.Base64 != "" {
		return nested.Qrcode.Base64
	}

	var stringQR struct {
		Qrcode string `json:"qrcode"`
	}
	if err := json.Unmarshal(data, &stringQR); err == nil && stringQR.Qrcode != "" {
		return stringQR.Qrcode
	}

	var topBase64 struct {
		Base64 string `json:"base64"`
	}
	if err := json.Unmarshal(data, &topBase64); err == nil && topBase64.Base64 != "" {
		return topBase64.Base64
	}

	return ""
}

type apiError struct {
	status int
	body   string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("evolution API returned status %d: %s", e.status, truncate(e.body, 200))
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
