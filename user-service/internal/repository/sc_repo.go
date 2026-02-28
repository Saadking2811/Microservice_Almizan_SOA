package repository

import (
	"database/sql"

	"github.com/eThiqa/back/user-service/internal/models"
	"github.com/google/uuid"
)

// SCRepository handles database operations for services_contractants.
type SCRepository struct {
	db *sql.DB
}

// NewSCRepository creates a new SCRepository.
func NewSCRepository(db *sql.DB) *SCRepository {
	return &SCRepository{db: db}
}

// GetByID retrieves an SC record by profile ID.
func (r *SCRepository) GetByID(id uuid.UUID) (*models.ServiceContractant, error) {
	sc := &models.ServiceContractant{}
	query := `
		SELECT id, organism_name, organism_type, sector, function_title,
		       address, wilaya, commune, budget_code, created_at, updated_at
		FROM services_contractants WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&sc.ID, &sc.OrganismName, &sc.OrganismType, &sc.Sector,
		&sc.FunctionTitle, &sc.Address, &sc.Wilaya, &sc.Commune,
		&sc.BudgetCode, &sc.CreatedAt, &sc.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return sc, err
}

// Upsert creates or updates an SC record.
func (r *SCRepository) Upsert(sc *models.ServiceContractant) error {
	query := `
		INSERT INTO services_contractants (
			id, organism_name, organism_type, sector, function_title,
			address, wilaya, commune, budget_code
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (id) DO UPDATE SET
			organism_name  = EXCLUDED.organism_name,
			organism_type  = EXCLUDED.organism_type,
			sector         = EXCLUDED.sector,
			function_title = EXCLUDED.function_title,
			address        = EXCLUDED.address,
			wilaya         = EXCLUDED.wilaya,
			commune        = EXCLUDED.commune,
			budget_code    = EXCLUDED.budget_code
		RETURNING created_at, updated_at
	`
	return r.db.QueryRow(query,
		sc.ID, sc.OrganismName, sc.OrganismType, sc.Sector,
		sc.FunctionTitle, sc.Address, sc.Wilaya, sc.Commune,
		sc.BudgetCode,
	).Scan(&sc.CreatedAt, &sc.UpdatedAt)
}

// Delete removes an SC record.
func (r *SCRepository) Delete(id uuid.UUID) error {
	_, err := r.db.Exec("DELETE FROM services_contractants WHERE id = $1", id)
	return err
}
