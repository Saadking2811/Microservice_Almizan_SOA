package models

import (
	"time"

	"github.com/google/uuid"
)

// ServiceContractant represents a government entity (acheteur public).
// Linked 1:1 to a Profile (same UUID).
type ServiceContractant struct {
	ID            uuid.UUID `json:"id"`
	OrganismName  string    `json:"organism_name"`
	OrganismType  string    `json:"organism_type"`
	Sector        string    `json:"sector"`
	FunctionTitle string    `json:"function_title"`
	Address       string    `json:"address"`
	Wilaya        string    `json:"wilaya"`
	Commune       string    `json:"commune"`
	BudgetCode    string    `json:"budget_code"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
