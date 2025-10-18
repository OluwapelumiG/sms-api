package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"sms-app/sms"

	"go.uber.org/zap"
)

// HTTPProvider implements SMSProvider using HTTP REST API
type HTTPProvider struct {
	client   *http.Client
	config   HTTPConfig
	logger   *zap.Logger
	isHealthy bool
}

// HTTPConfig holds HTTP provider configuration
type HTTPConfig struct {
	Name        string
	BaseURL     string
	APIKey      string
	Username    string
	Password    string
	Priority    int
	Enabled     bool
	MaxRetries  int
	Timeout     time.Duration
	CostPerSMS  float64
	// Provider-specific fields
	FromField   string // Field name for sender (e.g., "from", "sender")
	ToField     string // Field name for recipient (e.g., "to", "recipient")
	TextField   string // Field name for message (e.g., "text", "message", "body")
	AuthType    string // "apikey", "basic", "bearer"
}

// HTTPResponse represents a generic HTTP response
type HTTPResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Error   string      `json:"error"`
}

// NewHTTPProvider creates a new HTTP provider
func NewHTTPProvider(config HTTPConfig, logger *zap.Logger) *HTTPProvider {
	return &HTTPProvider{
		client: &http.Client{
			Timeout: config.Timeout,
		},
		config:    config,
		logger:    logger,
		isHealthy: true,
	}
}

// SendSMS sends an SMS via HTTP API
func (p *HTTPProvider) SendSMS(ctx context.Context, message sms.SMSMessage) error {
	// Prepare request payload
	payload := map[string]interface{}{
		p.config.FromField: "SMS-API",
		p.config.ToField:   message.Recipient,
		p.config.TextField: message.Message,
	}

	// Add message ID if supported
	if message.ID != "" {
		payload["message_id"] = message.ID
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request payload: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", p.config.BaseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "SMS-API/1.0")

	// Set authentication
	if err := p.setAuth(req); err != nil {
		return fmt.Errorf("failed to set authentication: %w", err)
	}

	// Send request
	resp, err := p.client.Do(req)
	if err != nil {
		p.isHealthy = false
		return fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Check HTTP status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		p.isHealthy = false
		return fmt.Errorf("HTTP request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var httpResp HTTPResponse
	if err := json.Unmarshal(body, &httpResp); err != nil {
		// If response is not JSON, just log the raw response
		p.logger.Info("SMS sent via HTTP provider",
			zap.String("provider", p.config.Name),
			zap.String("recipient", message.Recipient),
			zap.String("response", string(body)),
		)
		return nil
	}

	// Check response success
	if !httpResp.Success {
		p.isHealthy = false
		return fmt.Errorf("provider returned error: %s", httpResp.Error)
	}

	p.logger.Info("SMS sent successfully via HTTP provider",
		zap.String("provider", p.config.Name),
		zap.String("recipient", message.Recipient),
		zap.String("message_id", message.ID),
	)

	return nil
}

// GetBalance returns the provider balance
func (p *HTTPProvider) GetBalance() (float64, error) {
	// This would need to be implemented based on the provider's balance API
	// For now, return a placeholder
	return 100.0, nil
}

// GetStatus returns the provider status
func (p *HTTPProvider) GetStatus() (sms.ProviderStatus, error) {
	if p.isHealthy {
		return sms.ProviderStatusHealthy, nil
	}
	return sms.ProviderStatusUnhealthy, nil
}

// IsHealthy checks if the provider is healthy
func (p *HTTPProvider) IsHealthy() bool {
	return p.isHealthy
}

// GetName returns the provider name
func (p *HTTPProvider) GetName() string {
	return p.config.Name
}

// GetCost returns the cost per SMS
func (p *HTTPProvider) GetCost() float64 {
	return p.config.CostPerSMS
}

// setAuth sets the appropriate authentication header
func (p *HTTPProvider) setAuth(req *http.Request) error {
	switch p.config.AuthType {
	case "apikey":
		req.Header.Set("X-API-Key", p.config.APIKey)
	case "bearer":
		req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	case "basic":
		req.SetBasicAuth(p.config.Username, p.config.Password)
	default:
		return fmt.Errorf("unsupported auth type: %s", p.config.AuthType)
	}
	return nil
}

// HealthCheck performs a health check on the provider
func (p *HTTPProvider) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", p.config.BaseURL+"/health", nil)
	if err != nil {
		return err
	}

	if err := p.setAuth(req); err != nil {
		return err
	}

	resp, err := p.client.Do(req)
	if err != nil {
		p.isHealthy = false
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		p.isHealthy = true
		return nil
	}

	p.isHealthy = false
	return fmt.Errorf("health check failed with status %d", resp.StatusCode)
}
