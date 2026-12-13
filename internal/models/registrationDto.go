package models

import "time"

type RegistrationRequest struct {
	From time.Time `json:"from" binding:"required" example:"2026-09-01T09:00:00Z"`
	To   time.Time `json:"to" binding:"required" example:"2026-09-15T17:00:00Z"`
}
