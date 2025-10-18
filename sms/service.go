package sms

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"sms-app/models"
	"sms-app/redis"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Service struct {
	db          *pgxpool.Pool
	redisClient *redis.Client
	smppClient  *SMPPClient
	logger      *zap.Logger
}

func NewService(db *pgxpool.Pool, redisClient *redis.Client, smppClient *SMPPClient, logger *zap.Logger) *Service {
	return &Service{
		db:          db,
		redisClient: redisClient,
		smppClient:  smppClient,
		logger:      logger,
	}
}

func (s *Service) SendSMS(ctx context.Context, userID uuid.UUID, req models.SMSSendRequest) (*models.SMSResponse, error) {
	// Create SMS record
	sms := &models.SMS{
		ID:        uuid.New(),
		UserID:    userID,
		Recipient: req.Recipient,
		Message:   req.Message,
		Status:    models.SMSStatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Save to database
	if err := s.saveSMS(ctx, sms); err != nil {
		return nil, fmt.Errorf("failed to save SMS: %w", err)
	}

	// Queue for processing
	if err := s.queueSMS(ctx, sms); err != nil {
		s.logger.Error("Failed to queue SMS", zap.Error(err))
		// Update status to failed
		s.updateSMSStatus(ctx, sms.ID, models.SMSStatusFailed, "", err.Error())
	}

	return s.smsToResponse(sms), nil
}

func (s *Service) GetSMSList(ctx context.Context, userID uuid.UUID, page, limit int) (*models.SMSListResponse, error) {
	offset := (page - 1) * limit

	query := `
		SELECT id, user_id, recipient, message, status, provider_id, error_msg, 
		       sent_at, delivered_at, created_at, updated_at
		FROM sms 
		WHERE user_id = $1 
		ORDER BY created_at DESC 
		LIMIT $2 OFFSET $3
	`

	rows, err := s.db.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query SMS list: %w", err)
	}
	defer rows.Close()

	var smsList []models.SMSResponse
	for rows.Next() {
		var sms models.SMS
		err := rows.Scan(
			&sms.ID, &sms.UserID, &sms.Recipient, &sms.Message, &sms.Status,
			&sms.ProviderID, &sms.ErrorMsg, &sms.SentAt, &sms.DeliveredAt,
			&sms.CreatedAt, &sms.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan SMS: %w", err)
		}
		smsList = append(smsList, *s.smsToResponse(&sms))
	}

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) FROM sms WHERE user_id = $1"
	err = s.db.QueryRow(ctx, countQuery, userID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count SMS: %w", err)
	}

	return &models.SMSListResponse{
		SMSs:  smsList,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (s *Service) ProcessSMSQueue(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// Dequeue SMS from Redis
			smsData, err := s.redisClient.DequeueSMS(ctx, 5*time.Second)
			if err != nil {
				if err.Error() != "redis: nil" {
					s.logger.Error("Failed to dequeue SMS", zap.Error(err))
				}
				continue
			}

			// Parse SMS data
			var sms models.SMS
			if err := json.Unmarshal([]byte(smsData), &sms); err != nil {
				s.logger.Error("Failed to unmarshal SMS data", zap.Error(err))
				continue
			}

			// Process SMS
			if err := s.processSMS(ctx, &sms); err != nil {
				s.logger.Error("Failed to process SMS", 
					zap.String("sms_id", sms.ID.String()),
					zap.Error(err),
				)
			}
		}
	}
}

func (s *Service) processSMS(ctx context.Context, sms *models.SMS) error {
	// Update status to sent
	now := time.Now()
	s.updateSMSStatus(ctx, sms.ID, models.SMSStatusSent, "", "")

	// Send via SMPP
	message := SMSMessage{
		ID:        sms.ID.String(),
		Recipient: sms.Recipient,
		Message:   sms.Message,
	}

	if err := s.smppClient.SendSMS(ctx, message); err != nil {
		s.updateSMSStatus(ctx, sms.ID, models.SMSStatusFailed, "", err.Error())
		return fmt.Errorf("failed to send SMS via SMPP: %w", err)
	}

	// Update sent_at timestamp
	query := "UPDATE sms SET sent_at = $1, updated_at = $2 WHERE id = $3"
	_, err := s.db.Exec(ctx, query, now, now, sms.ID)
	if err != nil {
		s.logger.Error("Failed to update sent_at timestamp", zap.Error(err))
	}

	return nil
}

func (s *Service) saveSMS(ctx context.Context, sms *models.SMS) error {
	query := `
		INSERT INTO sms (id, user_id, recipient, message, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := s.db.Exec(ctx, query,
		sms.ID, sms.UserID, sms.Recipient, sms.Message, sms.Status,
		sms.CreatedAt, sms.UpdatedAt,
	)
	return err
}

func (s *Service) queueSMS(ctx context.Context, sms *models.SMS) error {
	smsData, err := json.Marshal(sms)
	if err != nil {
		return fmt.Errorf("failed to marshal SMS: %w", err)
	}

	return s.redisClient.EnqueueSMS(ctx, string(smsData))
}

func (s *Service) updateSMSStatus(ctx context.Context, smsID uuid.UUID, status models.SMSStatus, providerID, errorMsg string) {
	query := `
		UPDATE sms 
		SET status = $1, provider_id = $2, error_msg = $3, updated_at = $4
		WHERE id = $5
	`
	_, err := s.db.Exec(ctx, query, status, providerID, errorMsg, time.Now(), smsID)
	if err != nil {
		s.logger.Error("Failed to update SMS status", 
			zap.String("sms_id", smsID.String()),
			zap.Error(err),
		)
	}
}

func (s *Service) smsToResponse(sms *models.SMS) *models.SMSResponse {
	return &models.SMSResponse{
		ID:          sms.ID,
		Recipient:   sms.Recipient,
		Message:     sms.Message,
		Status:      sms.Status,
		ProviderID:  sms.ProviderID,
		ErrorMsg:    sms.ErrorMsg,
		SentAt:      sms.SentAt,
		DeliveredAt: sms.DeliveredAt,
		CreatedAt:   sms.CreatedAt,
		UpdatedAt:   sms.UpdatedAt,
	}
}
