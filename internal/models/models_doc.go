package models

/*
Database Models Documentation
==============================

This file contains the database models for the Stocky application using GORM.

## Tables

### 1. rewards
Stores reward information for users.

Fields:
- id: Primary key (auto-increment)
- user_id: User identifier (indexed)
- symbol: Stock symbol (indexed)
- shares: Number of shares with NUMERIC(18,6) precision
- rewarded_at: Timestamp when reward was given
- created_at: Record creation timestamp (auto-managed by GORM)
- updated_at: Record update timestamp (auto-managed by GORM)

Relationships:
- Has many LedgerEntries (cascade delete/update)

### 2. ledger_entries
Stores ledger entries for accounting transactions.

Fields:
- id: Primary key (auto-increment)
- reward_id: Foreign key to rewards.id (nullable, indexed)
- user_id: User identifier (indexed)
- symbol: Stock symbol (nullable, indexed)
- entry_type: ENUM("DEBIT", "CREDIT") - Type of entry
- amount: Transaction amount with NUMERIC(18,4) precision
- currency: ENUM("INR", "SHARES") - Currency type
- ledger_account: ENUM values for account classification
- created_at: Record creation timestamp (auto-managed by GORM)

ENUM Values for ledger_account:
- STOCK_ASSET: Stock holdings
- CASH: Cash account
- BROKERAGE_FEE: Brokerage charges
- STT_FEE: Securities Transaction Tax
- GST_FEE: Goods and Services Tax
- EXCHANGE_FEE: Exchange charges

Relationships:
- Belongs to Reward (optional, via reward_id FK)

## ENUM Implementation

ENUMs are implemented using custom types with Scan/Value methods:
- EntryType: Implements sql.Scanner and driver.Valuer
- Currency: Implements sql.Scanner and driver.Valuer
- LedgerAccount: Implements sql.Scanner and driver.Valuer

This allows GORM to properly handle the ENUM values during database operations.

## Numeric Precision

- shares: NUMERIC(18,6) - 18 total digits, 6 decimal places
- amount: NUMERIC(18,4) - 18 total digits, 4 decimal places

These are stored as float64 in Go but mapped to PostgreSQL NUMERIC type
for exact decimal precision in the database.

## Indexes

The following indexes are created automatically:
- rewards.user_id
- rewards.symbol
- ledger_entries.reward_id
- ledger_entries.user_id
- ledger_entries.symbol
- ledger_entries.ledger_account

## Foreign Key Constraints

- ledger_entries.reward_id → rewards.id
  - ON UPDATE CASCADE
  - ON DELETE CASCADE

## Migrations

Run migrations using db.Migrate() which calls GORM's AutoMigrate.
CHECK constraints for ENUMs are added via db.CreateEnumTypes().

## Usage Examples

### Creating a Reward:
```go
reward := &models.Reward{
    UserID:     "user123",
    Symbol:     "AAPL",
    Shares:     10.5,
    RewardedAt: time.Now(),
}
db.DB.Create(reward)
```

### Creating a Ledger Entry:
```go
entry := &models.LedgerEntry{
    RewardID:      &reward.ID,
    UserID:        "user123",
    Symbol:        ptr.String("AAPL"),
    EntryType:     models.EntryTypeDebit,
    Amount:        1500.50,
    Currency:      models.CurrencyINR,
    LedgerAccount: models.LedgerAccountCash,
}
db.DB.Create(entry)
```

### Querying with Relationships:
```go
var reward models.Reward
db.DB.Preload("LedgerEntries").First(&reward, 1)
```

*/
