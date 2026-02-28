package repository

import (
	"database/sql"
	"fmt"

	"github.com/eThiqa/back/user-service/internal/models"
	"github.com/google/uuid"
)

// ProfileRepository handles all database operations for profiles.
type ProfileRepository struct {
	db *sql.DB
}

// NewProfileRepository creates a new ProfileRepository.
func NewProfileRepository(db *sql.DB) *ProfileRepository {
	return &ProfileRepository{db: db}
}

// Create inserts a new profile into the database.
func (r *ProfileRepository) Create(p *models.Profile) error {
	query := `
		INSERT INTO profiles (id, email, first_name, last_name, phone, avatar_url, bio, role, verified, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING created_at, updated_at
	`
	return r.db.QueryRow(query,
		p.ID, p.Email, p.FirstName, p.LastName, p.Phone,
		p.AvatarURL, p.Bio, p.Role, p.Verified, p.IsActive,
	).Scan(&p.CreatedAt, &p.UpdatedAt)
}

// GetByID retrieves a profile by its UUID.
func (r *ProfileRepository) GetByID(id uuid.UUID) (*models.Profile, error) {
	p := &models.Profile{}
	query := `
		SELECT id, email, first_name, last_name, phone, avatar_url, bio,
		       role, verified, is_active, created_at, updated_at
		FROM profiles WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&p.ID, &p.Email, &p.FirstName, &p.LastName, &p.Phone,
		&p.AvatarURL, &p.Bio, &p.Role, &p.Verified, &p.IsActive,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

// GetByEmail retrieves a profile by email.
func (r *ProfileRepository) GetByEmail(email string) (*models.Profile, error) {
	p := &models.Profile{}
	query := `
		SELECT id, email, first_name, last_name, phone, avatar_url, bio,
		       role, verified, is_active, created_at, updated_at
		FROM profiles WHERE email = $1
	`
	err := r.db.QueryRow(query, email).Scan(
		&p.ID, &p.Email, &p.FirstName, &p.LastName, &p.Phone,
		&p.AvatarURL, &p.Bio, &p.Role, &p.Verified, &p.IsActive,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

// Update updates a profile's fields.
func (r *ProfileRepository) Update(id uuid.UUID, firstName, lastName, phone, avatarURL, bio string) (*models.Profile, error) {
	p := &models.Profile{}
	query := `
		UPDATE profiles
		SET first_name = $2, last_name = $3, phone = $4, avatar_url = $5, bio = $6
		WHERE id = $1
		RETURNING id, email, first_name, last_name, phone, avatar_url, bio,
		          role, verified, is_active, created_at, updated_at
	`
	err := r.db.QueryRow(query, id, firstName, lastName, phone, avatarURL, bio).Scan(
		&p.ID, &p.Email, &p.FirstName, &p.LastName, &p.Phone,
		&p.AvatarURL, &p.Bio, &p.Role, &p.Verified, &p.IsActive,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

// SetVerified updates the verified status of a profile (admin action).
func (r *ProfileRepository) SetVerified(id uuid.UUID, verified bool) (*models.Profile, error) {
	p := &models.Profile{}
	query := `
		UPDATE profiles SET verified = $2
		WHERE id = $1
		RETURNING id, email, first_name, last_name, phone, avatar_url, bio,
		          role, verified, is_active, created_at, updated_at
	`
	err := r.db.QueryRow(query, id, verified).Scan(
		&p.ID, &p.Email, &p.FirstName, &p.LastName, &p.Phone,
		&p.AvatarURL, &p.Bio, &p.Role, &p.Verified, &p.IsActive,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

// SetRole changes the role of a user (admin action).
func (r *ProfileRepository) SetRole(id uuid.UUID, role string) (*models.Profile, error) {
	p := &models.Profile{}
	query := `
		UPDATE profiles SET role = $2
		WHERE id = $1
		RETURNING id, email, first_name, last_name, phone, avatar_url, bio,
		          role, verified, is_active, created_at, updated_at
	`
	err := r.db.QueryRow(query, id, role).Scan(
		&p.ID, &p.Email, &p.FirstName, &p.LastName, &p.Phone,
		&p.AvatarURL, &p.Bio, &p.Role, &p.Verified, &p.IsActive,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

// SetActive activates/deactivates a profile (soft delete).
func (r *ProfileRepository) SetActive(id uuid.UUID, active bool) error {
	_, err := r.db.Exec("UPDATE profiles SET is_active = $2 WHERE id = $1", id, active)
	return err
}

// Delete permanently removes a profile.
func (r *ProfileRepository) Delete(id uuid.UUID) error {
	_, err := r.db.Exec("DELETE FROM profiles WHERE id = $1", id)
	return err
}

// List returns a paginated list of profiles with optional role filter.
func (r *ProfileRepository) List(page, limit int, roleFilter string) ([]*models.Profile, int64, error) {
	var totalCount int64

	// Count query
	countQuery := "SELECT COUNT(*) FROM profiles"
	countArgs := []interface{}{}
	if roleFilter != "" {
		countQuery += " WHERE role = $1"
		countArgs = append(countArgs, roleFilter)
	}
	if err := r.db.QueryRow(countQuery, countArgs...).Scan(&totalCount); err != nil {
		return nil, 0, err
	}

	// Data query
	offset := (page - 1) * limit
	dataQuery := `
		SELECT id, email, first_name, last_name, phone, avatar_url, bio,
		       role, verified, is_active, created_at, updated_at
		FROM profiles
	`
	dataArgs := []interface{}{}
	argIdx := 1

	if roleFilter != "" {
		dataQuery += fmt.Sprintf(" WHERE role = $%d", argIdx)
		dataArgs = append(dataArgs, roleFilter)
		argIdx++
	}

	dataQuery += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
	dataArgs = append(dataArgs, limit, offset)

	rows, err := r.db.Query(dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var profiles []*models.Profile
	for rows.Next() {
		p := &models.Profile{}
		if err := rows.Scan(
			&p.ID, &p.Email, &p.FirstName, &p.LastName, &p.Phone,
			&p.AvatarURL, &p.Bio, &p.Role, &p.Verified, &p.IsActive,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		profiles = append(profiles, p)
	}

	return profiles, totalCount, nil
}

// Search searches profiles by name or email.
func (r *ProfileRepository) Search(query string, limit int) ([]*models.Profile, error) {
	sqlQuery := `
		SELECT id, email, first_name, last_name, phone, avatar_url, bio,
		       role, verified, is_active, created_at, updated_at
		FROM profiles
		WHERE first_name ILIKE $1 OR last_name ILIKE $1 OR email ILIKE $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	pattern := "%" + query + "%"
	rows, err := r.db.Query(sqlQuery, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []*models.Profile
	for rows.Next() {
		p := &models.Profile{}
		if err := rows.Scan(
			&p.ID, &p.Email, &p.FirstName, &p.LastName, &p.Phone,
			&p.AvatarURL, &p.Bio, &p.Role, &p.Verified, &p.IsActive,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		profiles = append(profiles, p)
	}
	return profiles, nil
}
