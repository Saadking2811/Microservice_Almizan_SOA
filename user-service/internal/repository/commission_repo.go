package repository

import (
	"database/sql"

	"github.com/eThiqa/back/user-service/internal/models"
	"github.com/google/uuid"
)

// CommissionRepository handles database operations for commission_members.
type CommissionRepository struct {
	db *sql.DB
}

// NewCommissionRepository creates a new CommissionRepository.
func NewCommissionRepository(db *sql.DB) *CommissionRepository {
	return &CommissionRepository{db: db}
}

// Create inserts a new commission member.
func (r *CommissionRepository) Create(m *models.CommissionMember) error {
	query := `
		INSERT INTO commission_members (profile_id, commission_type, organism, title, speciality, is_active, appointed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(query,
		m.ProfileID, m.CommissionType, m.Organism, m.Title,
		m.Speciality, m.IsActive, m.AppointedAt,
	).Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt)
}

// GetByID retrieves a commission member by ID.
func (r *CommissionRepository) GetByID(id uuid.UUID) (*models.CommissionMember, error) {
	m := &models.CommissionMember{}
	query := `
		SELECT id, profile_id, commission_type, organism, title, speciality,
		       is_active, appointed_at, created_at, updated_at
		FROM commission_members WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&m.ID, &m.ProfileID, &m.CommissionType, &m.Organism,
		&m.Title, &m.Speciality, &m.IsActive, &m.AppointedAt,
		&m.CreatedAt, &m.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return m, err
}

// GetByProfileID retrieves all commission memberships for a profile.
func (r *CommissionRepository) GetByProfileID(profileID uuid.UUID) ([]*models.CommissionMember, error) {
	query := `
		SELECT id, profile_id, commission_type, organism, title, speciality,
		       is_active, appointed_at, created_at, updated_at
		FROM commission_members WHERE profile_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []*models.CommissionMember
	for rows.Next() {
		m := &models.CommissionMember{}
		if err := rows.Scan(
			&m.ID, &m.ProfileID, &m.CommissionType, &m.Organism,
			&m.Title, &m.Speciality, &m.IsActive, &m.AppointedAt,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, nil
}

// ListByType retrieves all commission members of a given type.
func (r *CommissionRepository) ListByType(commissionType string, page, limit int) ([]*models.CommissionMember, int64, error) {
	var count int64
	if err := r.db.QueryRow("SELECT COUNT(*) FROM commission_members WHERE commission_type = $1", commissionType).Scan(&count); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	query := `
		SELECT id, profile_id, commission_type, organism, title, speciality,
		       is_active, appointed_at, created_at, updated_at
		FROM commission_members WHERE commission_type = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(query, commissionType, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var members []*models.CommissionMember
	for rows.Next() {
		m := &models.CommissionMember{}
		if err := rows.Scan(
			&m.ID, &m.ProfileID, &m.CommissionType, &m.Organism,
			&m.Title, &m.Speciality, &m.IsActive, &m.AppointedAt,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		members = append(members, m)
	}
	return members, count, nil
}

// Update updates a commission member record.
func (r *CommissionRepository) Update(m *models.CommissionMember) error {
	query := `
		UPDATE commission_members
		SET commission_type = $2, organism = $3, title = $4,
		    speciality = $5, is_active = $6, appointed_at = $7
		WHERE id = $1
		RETURNING created_at, updated_at
	`
	return r.db.QueryRow(query,
		m.ID, m.CommissionType, m.Organism, m.Title,
		m.Speciality, m.IsActive, m.AppointedAt,
	).Scan(&m.CreatedAt, &m.UpdatedAt)
}

// Delete removes a commission member.
func (r *CommissionRepository) Delete(id uuid.UUID) error {
	_, err := r.db.Exec("DELETE FROM commission_members WHERE id = $1", id)
	return err
}
