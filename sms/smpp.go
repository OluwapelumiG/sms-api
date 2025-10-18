package sms

import (
	"context"
	"fmt"

	"github.com/fiorix/go-smpp/smpp"
	"github.com/fiorix/go-smpp/smpp/pdu/pdufield"
	"github.com/fiorix/go-smpp/smpp/pdu/pdutext"
	"go.uber.org/zap"
)

type SMPPClient struct {
	tx       *smpp.Transmitter
	conn     <-chan smpp.ConnStatus
	config   SMPPConfig
	logger   *zap.Logger
	isActive bool
}

type SMPPConfig struct {
	Host       string
	Port       int
	Username   string
	Password   string
	SystemType string
}

type SMSMessage struct {
	ID        string
	Recipient string
	Message   string
}


func NewSMPPClient(config SMPPConfig, logger *zap.Logger) *SMPPClient {
	return &SMPPClient{
		config:   config,
		logger:   logger,
		isActive: false,
	}
}

func (s *SMPPClient) Connect(ctx context.Context) error {
	// Create SMPP transmitter
	s.tx = &smpp.Transmitter{
		Addr:   fmt.Sprintf("%s:%d", s.config.Host, s.config.Port),
		User:   s.config.Username,
		Passwd: s.config.Password,
	}

	// Bind to SMPP server
	s.conn = s.tx.Bind()

	// Check initial connection status
	select {
	case status := <-s.conn:
		if status.Error() != nil {
			return fmt.Errorf("failed to connect to SMPP server: %w", status.Error())
		}
		s.logger.Info("SMPP connection established successfully",
			zap.String("host", s.config.Host),
			zap.Int("port", s.config.Port),
			zap.String("status", status.Status().String()),
		)
		s.isActive = true
	case <-ctx.Done():
		return ctx.Err()
	}

	// Start connection monitor goroutine
	go s.monitorConnection()

	return nil
}

func (s *SMPPClient) Disconnect() error {
	if s.tx != nil {
		s.isActive = false
		return s.tx.Close()
	}
	return nil
}

func (s *SMPPClient) SendSMS(ctx context.Context, message SMSMessage) error {
	if !s.isActive || s.tx == nil {
		return fmt.Errorf("SMPP client is not connected")
	}

	// Create short message
	sm := &smpp.ShortMessage{
		Src:      "SMS-API",
		Dst:      message.Recipient,
		Text:     pdutext.Raw(message.Message),
		Register: pdufield.NoDeliveryReceipt,
	}

	// Submit SMS
	resp, err := s.tx.Submit(sm)
	if err != nil {
		return fmt.Errorf("failed to submit SMS: %w", err)
	}

	s.logger.Info("SMS sent successfully",
		zap.String("message_id", message.ID),
		zap.String("recipient", message.Recipient),
		zap.String("resp_id", resp.RespID()),
	)

	return nil
}

func (s *SMPPClient) IsConnected() bool {
	return s.isActive && s.tx != nil
}

func (s *SMPPClient) monitorConnection() {
	for status := range s.conn {
		if status.Error() != nil {
			s.logger.Error("SMPP connection error",
				zap.Error(status.Error()),
				zap.String("status", status.Status().String()),
			)
			s.isActive = false
		} else {
			s.logger.Info("SMPP connection status",
				zap.String("status", status.Status().String()),
			)
			// Check if we're still connected
			if status.Status() == smpp.Connected {
				s.isActive = true
			} else {
				s.isActive = false
			}
		}
	}
	s.logger.Info("SMPP connection monitor stopped")
}