package models

import (
	"encoding/json"
	"time"
	"fmt"

	"github.com/google/uuid"
)

type Job struct {
	ID          string     `json:"id" gorm:"primaryKey; index:idx_job_id"`
	Type        string     `json:"type" gorm:"not null"`
	Attributes  string     `json:"attributes" gorm:"type:json"`
	Status      string     `json:"status" gorm:"not null;default:'pending'"`
	Results     string     `json:"results" gorm:"type:text"`
	Error       string     `json:"error" gorm:"type:text"`
	RetryCount  int        `json:"retry_count" gorm:"default:0"`
	MaxRetries  int        `json:"max_retries" gorm:"default:3"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at"`
}

type JobAttributes struct {
	Email       string `json:"email,omitempty"`
	PhoneNumber string `json:"phone_number,omitempty"`
	DeviceToken string `json:"device_token,omitempty"`
	Subject     string `json:"subject,omitempty"`
	Body        string `json:"body,omitempty"`
	Message     string `json:"message,omitempty"`
}

const (
	JobTypeEmail            = "send_email"
	JobTypeSMS              = "send_sms"
	JobTypePushNotification = "send_push_notification"

	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
)

func NewJob(jobType string, attributes JobAttributes) *Job {
	return &Job{
		ID:         uuid.New().String(),
		Type:       jobType,
		Attributes: attributes.String(),
		Status:     StatusPending,
		MaxRetries: 3,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}

func (ja JobAttributes) String() string {
	data, err := json.Marshal(ja)
	if err != nil {
		return fmt.Sprintf("error marshalling attributes: %v", err)
	}
	return string(data)
}

func ParseAttributes(s string) (JobAttributes, error) {
	var attrs JobAttributes
	err := json.Unmarshal([]byte(s), &attrs)
	if err != nil {
		return JobAttributes{}, fmt.Errorf("error unmarshalling attributes: %w", err)
	}
	return attrs, nil
}
