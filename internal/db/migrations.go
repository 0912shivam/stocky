package db

import (
	"stocky/internal/models"

	log "github.com/sirupsen/logrus"
)

// Migrate runs all database migrations
func Migrate() error {
	log.Info("Running database migrations...")

	// AutoMigrate will create tables, missing foreign keys, constraints, columns and indexes
	// It will NOT delete unused columns to protect your data
	if err := DB.AutoMigrate(
		&models.Reward{},
		&models.LedgerEntry{},
		&models.StockAdjustment{},
	); err != nil {
		log.WithError(err).Error("Failed to run database migrations")
		return err
	}

	log.Info("Database migrations completed successfully")
	return nil
}

// CreateEnumTypes creates custom ENUM types in PostgreSQL
// Note: GORM AutoMigrate doesn't create ENUM types automatically
// We're using VARCHAR with constraints instead for better compatibility
func CreateEnumTypes() error {
	log.Info("Checking enum types (using VARCHAR implementation)...")

	// Since we're using VARCHAR for ENUMs, we can add CHECK constraints
	// GORM doesn't create CHECK constraints automatically, so we'll add them manually

	// Add CHECK constraint for entry_type
	if err := DB.Exec(`
		DO $$ 
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint 
				WHERE conname = 'ledger_entries_entry_type_check'
			) THEN
				ALTER TABLE ledger_entries 
				ADD CONSTRAINT ledger_entries_entry_type_check 
				CHECK (entry_type IN ('DEBIT', 'CREDIT'));
			END IF;
		END $$;
	`).Error; err != nil {
		log.WithError(err).Warn("Failed to create entry_type CHECK constraint")
	}

	// Add CHECK constraint for currency
	if err := DB.Exec(`
		DO $$ 
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint 
				WHERE conname = 'ledger_entries_currency_check'
			) THEN
				ALTER TABLE ledger_entries 
				ADD CONSTRAINT ledger_entries_currency_check 
				CHECK (currency IN ('INR', 'SHARES'));
			END IF;
		END $$;
	`).Error; err != nil {
		log.WithError(err).Warn("Failed to create currency CHECK constraint")
	}

	// Add CHECK constraint for ledger_account
	if err := DB.Exec(`
		DO $$ 
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint 
				WHERE conname = 'ledger_entries_ledger_account_check'
			) THEN
				ALTER TABLE ledger_entries 
				ADD CONSTRAINT ledger_entries_ledger_account_check 
				CHECK (ledger_account IN ('STOCK_ASSET', 'CASH', 'BROKERAGE_FEE', 'STT_FEE', 'GST_FEE', 'EXCHANGE_FEE'));
			END IF;
		END $$;
	`).Error; err != nil {
		log.WithError(err).Warn("Failed to create ledger_account CHECK constraint")
	}

	// Add CHECK constraint for adjustment_type
	if err := DB.Exec(`
		DO $$ 
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_constraint 
				WHERE conname = 'stock_adjustments_adjustment_type_check'
			) THEN
				ALTER TABLE stock_adjustments 
				ADD CONSTRAINT stock_adjustments_adjustment_type_check 
				CHECK (adjustment_type IN ('SPLIT', 'REVERSE_SPLIT', 'DIVIDEND', 'MERGER'));
			END IF;
		END $$;
	`).Error; err != nil {
		log.WithError(err).Warn("Failed to create adjustment_type CHECK constraint")
	}

	log.Info("Enum type constraints checked/created successfully")
	return nil
}
