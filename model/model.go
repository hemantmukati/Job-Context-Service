package model

import (
	"time"

	"github.com/google/uuid"
)

type JobContext struct {
	JobID         uuid.UUID              `json:"job_id"`
	ProjectID     uuid.UUID              `json:"project_id"`
	UserID        uuid.UUID              `json:"user_id"`
	Priority      string                 `json:"priority"`
	CostLimit     float64                `json:"cost_limit"`
	Target        string                 `json:"target"`
	CurrentStatus string                 `json:"current_status"`
	Metadata      map[string]interface{} `json:"metadata"`
	Version       int                    `json:"version"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}
