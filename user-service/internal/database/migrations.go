package database

import (
	"database/sql"
	"fmt"
	"log"
)

// RunMigrations creates all required tables for the user-service.
// This follows the team agreement:
//   - Auth service owns connection info (email, password, role)
//   - User service owns PROFILE info (name, phone, verified etc.)
//   - OE and SC have separate tables (different fields)
//   - Profile ID = same UUID as auth user ID
//   - verified boolean — admin activates it
func RunMigrations(db *sql.DB) error {
	migrations := []struct {
		name string
		sql  string
	}{
		{
			name: "enable uuid extension",
			sql:  `CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`,
		},
		{
			name: "create profiles table",
			sql: `
				CREATE TABLE IF NOT EXISTS profiles (
					id          UUID PRIMARY KEY,
					email       VARCHAR(150) NOT NULL UNIQUE,
					first_name  VARCHAR(100) DEFAULT '',
					last_name   VARCHAR(100) DEFAULT '',
					phone       VARCHAR(30)  DEFAULT '',
					avatar_url  VARCHAR(500) DEFAULT '',
					bio         TEXT         DEFAULT '',
					role        VARCHAR(50)  NOT NULL DEFAULT 'user',
					verified    BOOLEAN      NOT NULL DEFAULT FALSE,
					is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
					created_at  TIMESTAMP    NOT NULL DEFAULT NOW(),
					updated_at  TIMESTAMP    NOT NULL DEFAULT NOW()
				);
			`,
		},
		{
			name: "create operateurs_economiques table",
			sql: `
				CREATE TABLE IF NOT EXISTS operateurs_economiques (
					id              UUID PRIMARY KEY REFERENCES profiles(id) ON DELETE CASCADE,
					company_name    VARCHAR(255) NOT NULL DEFAULT '',
					nif             VARCHAR(50)  UNIQUE DEFAULT NULL,
					nis             VARCHAR(50)  UNIQUE DEFAULT NULL,
					rc_number       VARCHAR(50)  UNIQUE DEFAULT NULL,
					capital         DECIMAL(20,2) DEFAULT 0,
					legal_form      VARCHAR(50)  DEFAULT '',
					sector          VARCHAR(100) DEFAULT '',
					address         TEXT         DEFAULT '',
					wilaya          VARCHAR(100) DEFAULT '',
					commune         VARCHAR(100) DEFAULT '',
					website         VARCHAR(255) DEFAULT '',
					year_founded    INTEGER      DEFAULT NULL,
					employee_count  INTEGER      DEFAULT 0,
					created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
					updated_at      TIMESTAMP    NOT NULL DEFAULT NOW()
				);
			`,
		},
		{
			name: "create services_contractants table",
			sql: `
				CREATE TABLE IF NOT EXISTS services_contractants (
					id              UUID PRIMARY KEY REFERENCES profiles(id) ON DELETE CASCADE,
					organism_name   VARCHAR(255) NOT NULL DEFAULT '',
					organism_type   VARCHAR(100) DEFAULT '',
					sector          VARCHAR(100) DEFAULT '',
					function_title  VARCHAR(150) DEFAULT '',
					address         TEXT         DEFAULT '',
					wilaya          VARCHAR(100) DEFAULT '',
					commune         VARCHAR(100) DEFAULT '',
					budget_code     VARCHAR(50)  DEFAULT '',
					created_at      TIMESTAMP    NOT NULL DEFAULT NOW(),
					updated_at      TIMESTAMP    NOT NULL DEFAULT NOW()
				);
			`,
		},
		{
			name: "create commission_members table",
			sql: `
				CREATE TABLE IF NOT EXISTS commission_members (
					id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
					profile_id       UUID NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
					commission_type  VARCHAR(50)  NOT NULL DEFAULT 'evaluation',
					organism         VARCHAR(255) DEFAULT '',
					title            VARCHAR(150) DEFAULT '',
					speciality       VARCHAR(150) DEFAULT '',
					is_active        BOOLEAN      NOT NULL DEFAULT TRUE,
					appointed_at     TIMESTAMP    DEFAULT NOW(),
					created_at       TIMESTAMP    NOT NULL DEFAULT NOW(),
					updated_at       TIMESTAMP    NOT NULL DEFAULT NOW(),
					UNIQUE(profile_id, commission_type)
				);
			`,
		},
		{
			name: "create updated_at trigger function",
			sql: `
				CREATE OR REPLACE FUNCTION update_updated_at_column()
				RETURNS TRIGGER AS $$
				BEGIN
					NEW.updated_at = NOW();
					RETURN NEW;
				END;
				$$ LANGUAGE plpgsql;
			`,
		},
		{
			name: "trigger profiles updated_at",
			sql: `
				DO $$ BEGIN
					IF NOT EXISTS (
						SELECT 1 FROM pg_trigger WHERE tgname = 'set_profiles_updated_at'
					) THEN
						CREATE TRIGGER set_profiles_updated_at
						BEFORE UPDATE ON profiles
						FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
					END IF;
				END $$;
			`,
		},
		{
			name: "trigger operateurs_economiques updated_at",
			sql: `
				DO $$ BEGIN
					IF NOT EXISTS (
						SELECT 1 FROM pg_trigger WHERE tgname = 'set_oe_updated_at'
					) THEN
						CREATE TRIGGER set_oe_updated_at
						BEFORE UPDATE ON operateurs_economiques
						FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
					END IF;
				END $$;
			`,
		},
		{
			name: "trigger services_contractants updated_at",
			sql: `
				DO $$ BEGIN
					IF NOT EXISTS (
						SELECT 1 FROM pg_trigger WHERE tgname = 'set_sc_updated_at'
					) THEN
						CREATE TRIGGER set_sc_updated_at
						BEFORE UPDATE ON services_contractants
						FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
					END IF;
				END $$;
			`,
		},
		{
			name: "trigger commission_members updated_at",
			sql: `
				DO $$ BEGIN
					IF NOT EXISTS (
						SELECT 1 FROM pg_trigger WHERE tgname = 'set_cm_updated_at'
					) THEN
						CREATE TRIGGER set_cm_updated_at
						BEFORE UPDATE ON commission_members
						FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
					END IF;
				END $$;
			`,
		},
		{
			name: "create indexes",
			sql: `
				CREATE INDEX IF NOT EXISTS idx_profiles_email    ON profiles(email);
				CREATE INDEX IF NOT EXISTS idx_profiles_role     ON profiles(role);
				CREATE INDEX IF NOT EXISTS idx_profiles_verified ON profiles(verified);
				CREATE INDEX IF NOT EXISTS idx_oe_nif            ON operateurs_economiques(nif);
				CREATE INDEX IF NOT EXISTS idx_oe_wilaya         ON operateurs_economiques(wilaya);
				CREATE INDEX IF NOT EXISTS idx_sc_organism_type  ON services_contractants(organism_type);
				CREATE INDEX IF NOT EXISTS idx_cm_profile_id     ON commission_members(profile_id);
				CREATE INDEX IF NOT EXISTS idx_cm_type           ON commission_members(commission_type);
			`,
		},
	}

	for _, m := range migrations {
		if _, err := db.Exec(m.sql); err != nil {
			return fmt.Errorf("migration '%s' failed: %w", m.name, err)
		}
		log.Printf("[DB] Migration OK: %s\n", m.name)
	}

	log.Println("[DB] All migrations completed successfully")
	return nil
}
