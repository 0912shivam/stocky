# Models Quick Reference

## ENUM Constants

### EntryType
```go
models.EntryTypeDebit   // "DEBIT"
models.EntryTypeCredit  // "CREDIT"
```

### Currency
```go
models.CurrencyINR     // "INR"
models.CurrencyShares  // "SHARES"
```

### LedgerAccount
```go
models.LedgerAccountStockAsset    // "STOCK_ASSET"
models.LedgerAccountCash          // "CASH"
models.LedgerAccountBrokerageFee  // "BROKERAGE_FEE"
models.LedgerAccountSTTFee        // "STT_FEE"
models.LedgerAccountGSTFee        // "GST_FEE"
models.LedgerAccountExchangeFee   // "EXCHANGE_FEE"
```

## Common Operations

### Create a Reward
```go
reward := &models.Reward{
    UserID:     "user123",
    Symbol:     "RELIANCE",
    Shares:     25.500000,
    RewardedAt: time.Now(),
}
result := db.DB.Create(reward)
if result.Error != nil {
    log.Error("Failed to create reward:", result.Error)
}
```

### Create Multiple Ledger Entries (Transaction)
```go
// Stock purchase with fees
tx := db.DB.Begin()

entries := []models.LedgerEntry{
    // Credit cash account
    {
        UserID:        "user123",
        Symbol:        ptr("RELIANCE"),
        EntryType:     models.EntryTypeCredit,
        Amount:        10000.00,
        Currency:      models.CurrencyINR,
        LedgerAccount: models.LedgerAccountCash,
    },
    // Debit stock asset
    {
        UserID:        "user123",
        Symbol:        ptr("RELIANCE"),
        EntryType:     models.EntryTypeDebit,
        Amount:        25.5000,
        Currency:      models.CurrencyShares,
        LedgerAccount: models.LedgerAccountStockAsset,
    },
    // Debit brokerage fee
    {
        UserID:        "user123",
        EntryType:     models.EntryTypeDebit,
        Amount:        20.00,
        Currency:      models.CurrencyINR,
        LedgerAccount: models.LedgerAccountBrokerageFee,
    },
}

for _, entry := range entries {
    if err := tx.Create(&entry).Error; err != nil {
        tx.Rollback()
        log.Error("Transaction failed:", err)
        return
    }
}

tx.Commit()
```

### Query Rewards with Ledger Entries
```go
var rewards []models.Reward
db.DB.Preload("LedgerEntries").
    Where("user_id = ?", "user123").
    Find(&rewards)
```

### Query Ledger Entries by Type
```go
var entries []models.LedgerEntry
db.DB.Where("entry_type = ? AND currency = ?", 
    models.EntryTypeDebit, 
    models.CurrencyINR).
    Order("created_at DESC").
    Find(&entries)
```

### Calculate User Balance
```go
type Balance struct {
    TotalDebit  float64
    TotalCredit float64
    NetBalance  float64
}

var balance Balance
db.DB.Model(&models.LedgerEntry{}).
    Where("user_id = ? AND currency = ?", "user123", models.CurrencyINR).
    Select(`
        SUM(CASE WHEN entry_type = 'DEBIT' THEN amount ELSE 0 END) as total_debit,
        SUM(CASE WHEN entry_type = 'CREDIT' THEN amount ELSE 0 END) as total_credit,
        SUM(CASE WHEN entry_type = 'DEBIT' THEN amount ELSE -amount END) as net_balance
    `).
    Scan(&balance)
```

### Get Entries by Account Type
```go
var cashEntries []models.LedgerEntry
db.DB.Where("ledger_account = ?", models.LedgerAccountCash).
    Order("created_at DESC").
    Limit(100).
    Find(&cashEntries)
```

### Link Ledger Entry to Reward
```go
rewardID := uint(1)
entry := &models.LedgerEntry{
    RewardID:      &rewardID,
    UserID:        "user123",
    Symbol:        ptr("AAPL"),
    EntryType:     models.EntryTypeDebit,
    Amount:        500.00,
    Currency:      models.CurrencyINR,
    LedgerAccount: models.LedgerAccountCash,
}
db.DB.Create(entry)
```

## Helper Functions

### String Pointer Helper
```go
func ptr(s string) *string {
    return &s
}

// Usage:
Symbol: ptr("AAPL"),
```

### Uint Pointer Helper
```go
func uintPtr(u uint) *uint {
    return &u
}

// Usage:
RewardID: uintPtr(reward.ID),
```

## Error Handling

### Check for Errors
```go
result := db.DB.Create(&reward)
if result.Error != nil {
    log.WithError(result.Error).Error("Failed to create reward")
    return result.Error
}
log.Infof("Created reward with ID: %d", reward.ID)
```

### Transaction Error Handling
```go
err := db.DB.Transaction(func(tx *gorm.DB) error {
    if err := tx.Create(&reward).Error; err != nil {
        return err
    }
    if err := tx.Create(&entry).Error; err != nil {
        return err
    }
    return nil
})

if err != nil {
    log.Error("Transaction failed:", err)
}
```

## Validation

### Validate Entry Type
```go
func isValidEntryType(et models.EntryType) bool {
    return et == models.EntryTypeDebit || et == models.EntryTypeCredit
}
```

### Validate Currency
```go
func isValidCurrency(c models.Currency) bool {
    return c == models.CurrencyINR || c == models.CurrencyShares
}
```

### Validate Ledger Account
```go
func isValidLedgerAccount(la models.LedgerAccount) bool {
    validAccounts := []models.LedgerAccount{
        models.LedgerAccountStockAsset,
        models.LedgerAccountCash,
        models.LedgerAccountBrokerageFee,
        models.LedgerAccountSTTFee,
        models.LedgerAccountGSTFee,
        models.LedgerAccountExchangeFee,
    }
    for _, valid := range validAccounts {
        if la == valid {
            return true
        }
    }
    return false
}
```
