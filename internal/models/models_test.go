package models_test

import (
	"stocky/internal/models"
	"testing"
	"time"
)

// Example of creating a reward
func ExampleReward() {
	reward := models.Reward{
		UserID:     "user123",
		Symbol:     "AAPL",
		Shares:     10.500000,
		RewardedAt: time.Now(),
	}
	
	_ = reward // Use in your database operations
}

// Example of creating a ledger entry with all fields
func ExampleLedgerEntry() {
	rewardID := uint(1)
	symbol := "AAPL"
	
	entry := models.LedgerEntry{
		RewardID:      &rewardID,
		UserID:        "user123",
		Symbol:        &symbol,
		EntryType:     models.EntryTypeDebit,
		Amount:        1500.5000,
		Currency:      models.CurrencyINR,
		LedgerAccount: models.LedgerAccountCash,
	}
	
	_ = entry // Use in your database operations
}

// Example of different entry types
func Example_entryTypes() {
	// Debit entry
	debitEntry := models.LedgerEntry{
		UserID:        "user123",
		EntryType:     models.EntryTypeDebit,
		Amount:        1000.00,
		Currency:      models.CurrencyINR,
		LedgerAccount: models.LedgerAccountCash,
	}
	
	// Credit entry
	creditEntry := models.LedgerEntry{
		UserID:        "user123",
		EntryType:     models.EntryTypeCredit,
		Amount:        500.00,
		Currency:      models.CurrencyINR,
		LedgerAccount: models.LedgerAccountBrokerageFee,
	}
	
	_, _ = debitEntry, creditEntry
}

// Example of different currencies
func Example_currencies() {
	// INR transaction
	inrEntry := models.LedgerEntry{
		UserID:        "user123",
		EntryType:     models.EntryTypeDebit,
		Amount:        5000.00,
		Currency:      models.CurrencyINR,
		LedgerAccount: models.LedgerAccountCash,
	}
	
	// Shares transaction
	sharesEntry := models.LedgerEntry{
		UserID:        "user123",
		EntryType:     models.EntryTypeCredit,
		Amount:        10.5000,
		Currency:      models.CurrencyShares,
		LedgerAccount: models.LedgerAccountStockAsset,
	}
	
	_, _ = inrEntry, sharesEntry
}

// Example of different ledger accounts
func Example_ledgerAccounts() {
	accounts := []models.LedgerAccount{
		models.LedgerAccountStockAsset,
		models.LedgerAccountCash,
		models.LedgerAccountBrokerageFee,
		models.LedgerAccountSTTFee,
		models.LedgerAccountGSTFee,
		models.LedgerAccountExchangeFee,
	}
	
	_ = accounts
}

// Test ENUM value methods
func TestEntryTypeValue(t *testing.T) {
	entryType := models.EntryTypeDebit
	val, err := entryType.Value()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if val != "DEBIT" {
		t.Errorf("Expected 'DEBIT', got %v", val)
	}
}

func TestCurrencyValue(t *testing.T) {
	currency := models.CurrencyINR
	val, err := currency.Value()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if val != "INR" {
		t.Errorf("Expected 'INR', got %v", val)
	}
}

func TestLedgerAccountValue(t *testing.T) {
	account := models.LedgerAccountCash
	val, err := account.Value()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if val != "CASH" {
		t.Errorf("Expected 'CASH', got %v", val)
	}
}

func TestEntryTypeScan(t *testing.T) {
	var entryType models.EntryType
	err := entryType.Scan("CREDIT")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if entryType != models.EntryTypeCredit {
		t.Errorf("Expected 'CREDIT', got %v", entryType)
	}
}

func TestCurrencyScan(t *testing.T) {
	var currency models.Currency
	err := currency.Scan("SHARES")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if currency != models.CurrencyShares {
		t.Errorf("Expected 'SHARES', got %v", currency)
	}
}

func TestLedgerAccountScan(t *testing.T) {
	var account models.LedgerAccount
	err := account.Scan("STOCK_ASSET")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if account != models.LedgerAccountStockAsset {
		t.Errorf("Expected 'STOCK_ASSET', got %v", account)
	}
}
