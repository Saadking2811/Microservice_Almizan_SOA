package models

import (
	"time"

	"github.com/google/uuid"
)

// OperateurEconomique represents an economic operator's company profile.
// Linked 1:1 to a Profile (same UUID).
type OperateurEconomique struct {
	ID            uuid.UUID `json:"id"`
	CompanyName   string    `json:"company_name"`
	NIF           *string   `json:"nif"`
	NIS           *string   `json:"nis"`
	RCNumber      *string   `json:"rc_number"`
	Capital       float64   `json:"capital"`
	LegalForm     string    `json:"legal_form"`
	Sector        string    `json:"sector"`
	Address       string    `json:"address"`
	Wilaya        string    `json:"wilaya"`
	Commune       string    `json:"commune"`
	Website       string    `json:"website"`
	YearFounded   *int      `json:"year_founded"`
	EmployeeCount int       `json:"employee_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
