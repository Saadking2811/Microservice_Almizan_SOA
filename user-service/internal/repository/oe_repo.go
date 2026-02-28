package repository

import (
	"database/sql"

	"github.com/eThiqa/back/user-service/internal/models"
	"github.com/google/uuid"
)

// OERepository handles database operations for operateurs_economiques.
type OERepository struct {
	db *sql.DB
}

// NewOERepository creates a new OERepository.
func NewOERepository(db *sql.DB) *OERepository {
	return &OERepository{db: db}
}

// GetByID retrieves an OE record by profile ID.
func (r *OERepository) GetByID(id uuid.UUID) (*models.OperateurEconomique, error) {
	oe := &models.OperateurEconomique{}
	query := `
		SELECT id, company_name, nif, nis, rc_number, capital, legal_form,
		       sector, address, wilaya, commune, website, year_founded,
		       employee_count, created_at, updated_at
		FROM operateurs_economiques WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&oe.ID, &oe.CompanyName, &oe.NIF, &oe.NIS, &oe.RCNumber,
		&oe.Capital, &oe.LegalForm, &oe.Sector, &oe.Address,
		&oe.Wilaya, &oe.Commune, &oe.Website, &oe.YearFounded,
		&oe.EmployeeCount, &oe.CreatedAt, &oe.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return oe, err
}

// Upsert creates or updates an OE record.
func (r *OERepository) Upsert(oe *models.OperateurEconomique) error {
	query := `
		INSERT INTO operateurs_economiques (
			id, company_name, nif, nis, rc_number, capital, legal_form,
			sector, address, wilaya, commune, website, year_founded, employee_count
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		ON CONFLICT (id) DO UPDATE SET
			company_name   = EXCLUDED.company_name,
			nif            = EXCLUDED.nif,
			nis            = EXCLUDED.nis,
			rc_number      = EXCLUDED.rc_number,
			capital        = EXCLUDED.capital,
			legal_form     = EXCLUDED.legal_form,
			sector         = EXCLUDED.sector,
			address        = EXCLUDED.address,
			wilaya         = EXCLUDED.wilaya,
			commune        = EXCLUDED.commune,
			website        = EXCLUDED.website,
			year_founded   = EXCLUDED.year_founded,
			employee_count = EXCLUDED.employee_count
		RETURNING created_at, updated_at
	`
	return r.db.QueryRow(query,
		oe.ID, oe.CompanyName, oe.NIF, oe.NIS, oe.RCNumber,
		oe.Capital, oe.LegalForm, oe.Sector, oe.Address,
		oe.Wilaya, oe.Commune, oe.Website, oe.YearFounded,
		oe.EmployeeCount,
	).Scan(&oe.CreatedAt, &oe.UpdatedAt)
}

// Delete removes an OE record.
func (r *OERepository) Delete(id uuid.UUID) error {
	_, err := r.db.Exec("DELETE FROM operateurs_economiques WHERE id = $1", id)
	return err
}
