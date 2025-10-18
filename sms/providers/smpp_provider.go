package providers

import (
	"context"
	"fmt"
	"time"

	"sms-app/sms"

	"github.com/fiorix/go-smpp/smpp"
	"github.com/fiorix/go-smpp/smpp/pdu/pdufield"
	"github.com/fiorix/go-smpp/smpp/pdu/pdutext"
	"go.uber.org/zap"
)

// SMPPProvider implements SMSProvider using SMPP protocol
type SMPPProvider struct {
	client   *smpp.Transmitter
	conn     <-chan smpp.ConnStatus
	config   SMPPConfig
	logger   *zap.Logger
	isActive bool
}

// SMPPConfig holds SMPP-specific configuration
type SMPPConfig struct {
	Name        string
	Host        string
	Port        int
	Username    string
	Password    string
	SystemType  string
	Priority    int
	Enabled     bool
	MaxRetries  int
	Timeout     time.Duration
	CostPerSMS  float64
}

// NewSMPPProvider creates a new SMPP provider
func NewSMPPProvider(config SMPPConfig, logger *zap.Logger) *SMPPProvider {
	return &SMPPProvider{
		config:   config,
		logger:   logger,
		isActive: false,
	}
}

// Connect establishes connection to SMPP server
func (p *SMPPProvider) Connect(ctx context.Context) error {
	// Create SMPP transmitter
	p.client = &smpp.Transmitter{
		Addr:   fmt.Sprintf("%s:%d", p.config.Host, p.config.Port),
		User:   p.config.Username,
		Passwd: p.config.Password,
	}

	// Bind to SMPP server
	p.conn = p.client.Bind()

	// Check initial connection status
	select {
	case status := <-p.conn:
		if status.Error() != nil {
			return fmt.Errorf("failed to connect to SMPP server: %w", status.Error())
		}
		p.logger.Info("SMPP provider connected successfully",
			zap.String("provider", p.config.Name),
			zap.String("host", p.config.Host),
			zap.Int("port", p.config.Port),
			zap.String("status", status.Status().String()),
		)
		p.isActive = true
	case <-ctx.Done():
		return ctx.Err()
	}

	// Start connection monitor goroutine
	go p.monitorConnection()

	return nil
}

// Disconnect closes the SMPP connection
func (p *SMPPProvider) Disconnect() error {
	if p.client != nil {
		p.isActive = false
		return p.client.Close()
	}
	return nil
}

// SendSMS sends an SMS via SMPP
func (p *SMPPProvider) SendSMS(ctx context.Context, message sms.SMSMessage) error {
	if !p.isActive || p.client == nil {
		return fmt.Errorf("SMPP provider is not connected")
	}

	// Create short message
	sm := &smpp.ShortMessage{
		Src:      "SMS-API",
		Dst:      message.Recipient,
		Text:     pdutext.Raw(message.Message),
		Register: pdufield.NoDeliveryReceipt,
	}

	// Submit SMS
	resp, err := p.client.Submit(sm)
	if err != nil {
		return fmt.Errorf("failed to submit SMS: %w", err)
	}

	p.logger.Info("SMS sent successfully via SMPP",
		zap.String("provider", p.config.Name),
		zap.String("message_id", message.ID),
		zap.String("recipient", message.Recipient),
		zap.String("resp_id", resp.RespID()),
	)

	return nil
}

// GetBalance returns the provider balance (SMPP doesn't provide this)
func (p *SMPPProvider) GetBalance() (float64, error) {
	// SMPP protocol doesn't provide balance information
	// This would need to be tracked separately or obtained via HTTP API
	return 0, fmt.Errorf("balance not available for SMPP provider")
}

// GetStatus returns the provider status
func (p *SMPPProvider) GetStatus() (sms.ProviderStatus, error) {
	if p.isActive && p.client != nil {
		return sms.ProviderStatusHealthy, nil
	}
	return sms.ProviderStatusUnhealthy, nil
}

// IsHealthy checks if the provider is healthy
func (p *SMPPProvider) IsHealthy() bool {
	return p.isActive && p.client != nil
}

// GetName returns the provider name
func (p *SMPPProvider) GetName() string {
	return p.config.Name
}

// GetCost returns the cost per SMS
func (p *SMPPProvider) GetCost() float64 {
	return p.config.CostPerSMS
}

// monitorConnection monitors the SMPP connection status
func (p *SMPPProvider) monitorConnection() {
	for status := range p.conn {
		if status.Error() != nil {
			p.logger.Error("SMPP provider connection error",
				zap.String("provider", p.config.Name),
				zap.Error(status.Error()),
				zap.String("status", status.Status().String()),
			)
			p.isActive = false
		} else {
			p.logger.Info("SMPP provider connection status",
				zap.String("provider", p.config.Name),
				zap.String("status", status.Status().String()),
			)
			// Check if we're still connected
			if status.Status() == smpp.Connected {
				p.isActive = true
			} else {
				p.isActive = false
			}
		}
	}
	p.logger.Info("SMPP provider connection monitor stopped",
		zap.String("provider", p.config.Name),
	)
}
