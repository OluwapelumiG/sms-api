package models

import (
	"time"

	"github.com/google/uuid"
)

type SMS struct {
	ID          uuid.UUID `json:"id" db:"id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	Recipient   string    `json:"recipient" db:"recipient"`
	Message     string    `json:"message" db:"message"`
	Status      SMSStatus `json:"status" db:"status"`
	ProviderID  string    `json:"provider_id,omitempty" db:"provider_id"`
	ErrorMsg    string    `json:"error_msg,omitempty" db:"error_msg"`
	SentAt      *time.Time `json:"sent_at,omitempty" db:"sent_at"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty" db:"delivered_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type SMSStatus string

const (
	SMSStatusPending   SMSStatus = "pending"
	SMSStatusSent      SMSStatus = "sent"
	SMSStatusDelivered SMSStatus = "delivered"
	SMSStatusFailed    SMSStatus = "failed"
)

type SMSSendRequest struct {
	Recipient string `json:"recipient" binding:"required,e164"`
	Message   string `json:"message" binding:"required,min=1,max=160"`
}

type SMSResponse struct {
	ID          uuid.UUID  `json:"id"`
	Recipient   string     `json:"recipient"`
	Message     string     `json:"message"`
	Status      SMSStatus  `json:"status"`
	ProviderID  string     `json:"provider_id,omitempty"`
	ErrorMsg    string     `json:"error_msg,omitempty"`
	SentAt      *time.Time `json:"sent_at,omitempty"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type SMSListResponse struct {
	SMSs  []SMSResponse `json:"sms"`
	Total int           `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}
