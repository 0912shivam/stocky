package models

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// EntryType represents the type of ledger entry
type EntryType string

const (
	EntryTypeDebit  EntryType = "DEBIT"
	EntryTypeCredit EntryType = "CREDIT"
)

// Scan implements the sql.Scanner interface
func (e *EntryType) Scan(value interface{}) error {
	if value == nil {
		*e = ""
		return nil
	}
	str, ok := value.(string)
	if !ok {
		bytes, ok := value.([]byte)
		if !ok {
			return fmt.Errorf("failed to unmarshal EntryType value: %v", value)
		}
		str = string(bytes)
	}
	*e = EntryType(str)
	return nil
}

// Value implements the driver.Valuer interface
func (e EntryType) Value() (driver.Value, error) {
	return string(e), nil
}

// Currency represents the currency type
type Currency string

const (
	CurrencyINR    Currency = "INR"
	CurrencyShares Currency = "SHARES"
)

// Scan implements the sql.Scanner interface
func (c *Currency) Scan(value interface{}) error {
	if value == nil {
		*c = ""
		return nil
	}
	str, ok := value.(string)
	if !ok {
		bytes, ok := value.([]byte)
		if !ok {
			return fmt.Errorf("failed to unmarshal Currency value: %v", value)
		}
		str = string(bytes)
	}
	*c = Currency(str)
	return nil
}

// Value implements the driver.Valuer interface
func (c Currency) Value() (driver.Value, error) {
	return string(c), nil
}

// LedgerAccount represents the ledger account type
type LedgerAccount string

const (
	LedgerAccountStockAsset   LedgerAccount = "STOCK_ASSET"
	LedgerAccountCash         LedgerAccount = "CASH"
	LedgerAccountBrokerageFee LedgerAccount = "BROKERAGE_FEE"
	LedgerAccountSTTFee       LedgerAccount = "STT_FEE"
	LedgerAccountGSTFee       LedgerAccount = "GST_FEE"
	LedgerAccountExchangeFee  LedgerAccount = "EXCHANGE_FEE"
)

// Scan implements the sql.Scanner interface
func (l *LedgerAccount) Scan(value interface{}) error {
	if value == nil {
		*l = ""
		return nil
	}
	str, ok := value.(string)
	if !ok {
		bytes, ok := value.([]byte)
		if !ok {
			return fmt.Errorf("failed to unmarshal LedgerAccount value: %v", value)
		}
		str = string(bytes)
	}
	*l = LedgerAccount(str)
	return nil
}

// Value implements the driver.Valuer interface
func (l LedgerAccount) Value() (driver.Value, error) {
	return string(l), nil
}

// Reward represents the rewards table
type Reward struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     string    `gorm:"not null;index" json:"user_id"`
	Symbol     string    `gorm:"not null;index" json:"symbol"`
	Shares     float64   `gorm:"type:numeric(18,6);not null" json:"shares"`
	RewardedAt time.Time `gorm:"not null" json:"rewarded_at"`
	Reversed   bool      `gorm:"default:false;not null;index" json:"reversed"`
	ReversedAt *time.Time `json:"reversed_at,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// Relationships
	LedgerEntries []LedgerEntry `gorm:"foreignKey:RewardID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"ledger_entries,omitempty"`
}

// TableName specifies the table name for Reward
func (Reward) TableName() string {
	return "rewards"
}

// LedgerEntry represents the ledger_entries table
type LedgerEntry struct {
	ID            uint          `gorm:"primaryKey" json:"id"`
	RewardID      *uint         `gorm:"index;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"reward_id"`
	UserID        string        `gorm:"not null;index" json:"user_id"`
	Symbol        *string       `gorm:"index" json:"symbol"`
	EntryType     EntryType     `gorm:"type:varchar(10);not null" json:"entry_type"`
	Amount        float64       `gorm:"type:numeric(18,4);not null" json:"amount"`
	Currency      Currency      `gorm:"type:varchar(10);not null" json:"currency"`
	LedgerAccount LedgerAccount `gorm:"type:varchar(20);not null;index" json:"ledger_account"`
	CreatedAt     time.Time     `json:"created_at"`

	// Relationships
	Reward *Reward `gorm:"foreignKey:RewardID" json:"reward,omitempty"`
}

// TableName specifies the table name for LedgerEntry
func (LedgerEntry) TableName() string {
	return "ledger_entries"
}

// AdjustmentType represents the type of stock adjustment
type AdjustmentType string

const (
	AdjustmentTypeSplit         AdjustmentType = "SPLIT"
	AdjustmentTypeReverseSplit  AdjustmentType = "REVERSE_SPLIT"
	AdjustmentTypeDividend      AdjustmentType = "DIVIDEND"
	AdjustmentTypeMerger        AdjustmentType = "MERGER"
)

// Scan implements the sql.Scanner interface for AdjustmentType
func (a *AdjustmentType) Scan(value interface{}) error {
	if value == nil {
		*a = ""
		return nil
	}
	str, ok := value.(string)
	if !ok {
		bytes, ok := value.([]byte)
		if !ok {
			return fmt.Errorf("failed to unmarshal AdjustmentType value: %v", value)
		}
		str = string(bytes)
	}
	*a = AdjustmentType(str)
	return nil
}

// Value implements the driver.Valuer interface for AdjustmentType
func (a AdjustmentType) Value() (driver.Value, error) {
	return string(a), nil
}

// StockAdjustment represents stock adjustments (splits, mergers, etc.)
type StockAdjustment struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	Symbol         string         `gorm:"not null;index" json:"symbol"`
	Factor         float64        `gorm:"type:numeric(18,6);not null" json:"factor"`
	AdjustmentType AdjustmentType `gorm:"type:varchar(20);not null" json:"adjustment_type"`
	EffectiveDate  time.Time      `gorm:"not null;index" json:"effective_date"`
	CreatedAt      time.Time      `json:"created_at"`
}

// TableName specifies the table name for StockAdjustment
func (StockAdjustment) TableName() string {
	return "stock_adjustments"
}
