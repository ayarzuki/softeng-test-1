package config

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func NewDB(cfg *Config) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	return db, nil
}

func RunMigrations(db *sql.DB) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS inventory (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) NOT NULL,
			sku VARCHAR(100) UNIQUE NOT NULL,
			customer VARCHAR(255) DEFAULT '',
			physical_stock INTEGER NOT NULL DEFAULT 0,
			reserved_stock INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS stock_in (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			inventory_id UUID NOT NULL REFERENCES inventory(id),
			quantity INTEGER NOT NULL CHECK (quantity > 0),
			status VARCHAR(20) NOT NULL DEFAULT 'CREATED' CHECK (status IN ('CREATED','IN_PROGRESS','DONE','CANCELLED')),
			notes TEXT DEFAULT '',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS stock_in_log (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			stock_in_id UUID NOT NULL REFERENCES stock_in(id),
			from_status VARCHAR(20) NOT NULL,
			to_status VARCHAR(20) NOT NULL,
			notes TEXT DEFAULT '',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS stock_out (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			inventory_id UUID NOT NULL REFERENCES inventory(id),
			quantity INTEGER NOT NULL CHECK (quantity > 0),
			status VARCHAR(20) NOT NULL DEFAULT 'DRAFT' CHECK (status IN ('DRAFT','ALLOCATED','IN_PROGRESS','DONE','CANCELLED')),
			notes TEXT DEFAULT '',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS stock_out_log (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			stock_out_id UUID NOT NULL REFERENCES stock_out(id),
			from_status VARCHAR(20) NOT NULL,
			to_status VARCHAR(20) NOT NULL,
			notes TEXT DEFAULT '',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_inventory_sku ON inventory(sku)`,
		`CREATE INDEX IF NOT EXISTS idx_inventory_name ON inventory(name)`,
		`CREATE INDEX IF NOT EXISTS idx_inventory_customer ON inventory(customer)`,
		`CREATE INDEX IF NOT EXISTS idx_stock_in_inventory ON stock_in(inventory_id)`,
		`CREATE INDEX IF NOT EXISTS idx_stock_in_status ON stock_in(status)`,
		`CREATE INDEX IF NOT EXISTS idx_stock_out_inventory ON stock_out(inventory_id)`,
		`CREATE INDEX IF NOT EXISTS idx_stock_out_status ON stock_out(status)`,
	}

	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return fmt.Errorf("migration failed: %w\nSQL: %s", err, m)
		}
	}

	return nil
}
