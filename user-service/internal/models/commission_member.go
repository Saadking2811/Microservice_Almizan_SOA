package models

import (
	"time"

	"github.com/google/uuid"
)

// CommissionMember represents membership in a commission
// (commission d'ouverture des plis, commission des marchés, etc.).
type CommissionMember struct {
	ID             uuid.UUID `json:"id"`
	ProfileID      uuid.UUID `json:"profile_id"`
	CommissionType string    `json:"commission_type"`
	Organism       string    `json:"organism"`
	Title          string    `json:"title"`
	Speciality     string    `json:"speciality"`
	IsActive       bool      `json:"is_active"`
	AppointedAt    time.Time `json:"appointed_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
