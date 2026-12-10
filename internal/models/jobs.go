package models

import "time"

type JobStatus string

const (
	StatusPending   JobStatus = "pending"
	StatusRunning   JobStatus = "running"
	StatusCompleted JobStatus = "completed"
	StatusFailed    JobStatus = "failed"
)

type JobType string

const (
	SendWelcomeEmail JobType = "send_welcome_email"
)

type Job struct {
	ID        int64
	Type      JobType
	Status    JobStatus
	Payload   []byte
	CreatedAt time.Time
}

type SendWelcomeEmailPayload struct {
	UserID int64 `json:"user_id"`
}
