package dto

import "github.com/google/uuid"

// ─── Profile DTOs ────────────────────────────────────────────────────────────

// CreateProfileRequest is sent by auth-service after a new user registers.
type CreateProfileRequest struct {
	ID    uuid.UUID `json:"id" binding:"required"`
	Email string    `json:"email" binding:"required,email"`
	Role  string    `json:"role" binding:"required,oneof=oe sc commission admin"`
}

// UpdateProfileRequest is used to update a user's profile.
type UpdateProfileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
}

// ─── OE DTOs ─────────────────────────────────────────────────────────────────

// UpdateOERequest is used to update an OE's company profile.
type UpdateOERequest struct {
	CompanyName   string  `json:"company_name"`
	NIF           *string `json:"nif"`
	NIS           *string `json:"nis"`
	RCNumber      *string `json:"rc_number"`
	Capital       float64 `json:"capital"`
	LegalForm     string  `json:"legal_form"`
	Sector        string  `json:"sector"`
	Address       string  `json:"address"`
	Wilaya        string  `json:"wilaya"`
	Commune       string  `json:"commune"`
	Website       string  `json:"website"`
	YearFounded   *int    `json:"year_founded"`
	EmployeeCount int     `json:"employee_count"`
}

// ─── SC DTOs ─────────────────────────────────────────────────────────────────

// UpdateSCRequest is used to update a Service Contractant's profile.
type UpdateSCRequest struct {
	OrganismName  string `json:"organism_name"`
	OrganismType  string `json:"organism_type"`
	Sector        string `json:"sector"`
	FunctionTitle string `json:"function_title"`
	Address       string `json:"address"`
	Wilaya        string `json:"wilaya"`
	Commune       string `json:"commune"`
	BudgetCode    string `json:"budget_code"`
}

// ─── Commission DTOs ─────────────────────────────────────────────────────────

// CreateCommissionMemberRequest is used to register a commission member.
type CreateCommissionMemberRequest struct {
	ProfileID      uuid.UUID `json:"profile_id" binding:"required"`
	CommissionType string    `json:"commission_type" binding:"required,oneof=ouverture_plis evaluation marches"`
	Organism       string    `json:"organism"`
	Title          string    `json:"title"`
	Speciality     string    `json:"speciality"`
}

// UpdateCommissionMemberRequest is used to update commission member info.
type UpdateCommissionMemberRequest struct {
	CommissionType string `json:"commission_type"`
	Organism       string `json:"organism"`
	Title          string `json:"title"`
	Speciality     string `json:"speciality"`
	IsActive       *bool  `json:"is_active"`
}

// ─── Admin DTOs ──────────────────────────────────────────────────────────────

// VerifyUserRequest is used by admin to verify/activate a user.
type VerifyUserRequest struct {
	Verified bool `json:"verified"`
}

// ChangeRoleRequest is used by admin to change a user's role.
type ChangeRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=oe sc commission admin"`
}

// ─── Response DTOs ───────────────────────────────────────────────────────────

// APIResponse is a generic response wrapper.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// PaginatedResponse wraps paginated results.
type PaginatedResponse struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalCount int64       `json:"total_count"`
	TotalPages int         `json:"total_pages"`
}

// ErrorResponse represents an API error.
type ErrorResponse struct {
	Error     string `json:"error"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}
