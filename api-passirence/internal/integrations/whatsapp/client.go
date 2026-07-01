package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"api-passirence/internal/config"
)

// Client performs HTTP calls to the WhatsApp API.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	enabled    bool
}

func NewClient(cfg config.WhatsAppConfig) *Client {
	return &Client{
		baseURL: cfg.BaseURL,
		apiKey:  cfg.APIKey,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
		},
		enabled: cfg.Enabled,
	}
}

func (c *Client) Enabled() bool {
	return c.enabled
}

func (c *Client) SendAppointmentConfirmation(
	ctx context.Context,
	payload AppointmentConfirmationRequest,
) error {
	return c.post(ctx, "/messages/appointment/confirmation", payload)
}

func (c *Client) SendAppointmentCancel(
	ctx context.Context,
	payload AppointmentCancelRequest,
) error {
	return c.post(ctx, "/messages/appointment/cancel", payload)
}

func (c *Client) SendAppointmentReminder(
	ctx context.Context,
	payload AppointmentReminderRequest,
) error {
	return c.post(ctx, "/messages/appointment/reminder", payload)
}

func (c *Client) SendTextMessage(ctx context.Context, payload SendMessageRequest) error {
	return c.post(ctx, "/messages/send", payload)
}

type whatsAppStatusResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Connected bool `json:"connected"`
	} `json:"data"`
}

// IsConnected verifica se a sessão WhatsApp está conectada via GET /whatsapp/status.
func (c *Client) IsConnected(ctx context.Context) (bool, error) {
	if !c.enabled {
		return false, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/whatsapp/status", nil)
	if err != nil {
		return false, fmt.Errorf("whatsapp: create status request: %w", err)
	}

	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("whatsapp: status request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false, fmt.Errorf("whatsapp: status %d: %s", resp.StatusCode, string(respBody))
	}

	var status whatsAppStatusResponse
	if err := json.Unmarshal(respBody, &status); err != nil {
		return false, fmt.Errorf("whatsapp: decode status response: %w", err)
	}

	return status.Data.Connected, nil
}

func (c *Client) post(ctx context.Context, path string, payload any) error {
	if !c.enabled {
		return nil
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("whatsapp: marshal payload: %w", err)
	}

	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("whatsapp: create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("whatsapp: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	var errResp apiErrorResponse
	if json.Unmarshal(respBody, &errResp) == nil && errResp.Error != "" {
		return fmt.Errorf("whatsapp: status %d: %s", resp.StatusCode, errResp.Error)
	}

	return fmt.Errorf("whatsapp: status %d: %s", resp.StatusCode, string(respBody))
}
