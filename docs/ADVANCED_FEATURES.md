# Advanced Features Documentation

## Overview

This document covers the advanced features implemented in Stocky:
- Price Service with Memory Cache
- Hourly Cron Job for Price Refresh
- Stock Adjustments (Splits, Reverse Splits, etc.)
- Reward Reversals

---

## 1. Price Service with Memory Cache

### Implementation: `internal/services/price_service.go`

### Features

- **Thread-Safe Cache**: Uses `sync.RWMutex` for concurrent access
- **Fallback Logic**: Returns cached prices when market API fails
- **95% Success Rate**: Simulates realistic market API availability
- **Last Fetch Tracking**: Stores timestamp for each price update

### Key Methods

#### `GetRandomPrice(symbol string) float64`
```go
// Fetches price from market API (95% success)
// Falls back to cached price on failure
// Stores new prices in cache
// Returns random price between 1000-3000 if no cache exists
```

#### `GetCachedPrice(symbol string) (float64, bool)`
```go
// Thread-safe read-only access to cached prices
// Returns (price, true) if cached, (0, false) if not found
```

#### `RefreshAllPrices() int`
```go
// Refreshes all cached symbols
// Used by cron job for scheduled updates
// Returns count of refreshed symbols
```

### Usage Example

```go
priceService := NewPriceService()

// Get price (with cache and fallback)
price := priceService.GetRandomPrice("RELIANCE")

// Check if price is cached
if cachedPrice, ok := priceService.GetCachedPrice("RELIANCE"); ok {
    fmt.Printf("Cached price: %.2f\n", cachedPrice)
}

// Refresh all prices
count := priceService.RefreshAllPrices()
fmt.Printf("Refreshed %d symbols\n", count)
```

---

## 2. Hourly Cron Job

### Implementation: `internal/services/cron_service.go`

### Features

- **Scheduled Refresh**: Runs every hour at minute 0 (e.g., 10:00, 11:00)
- **Automatic Start**: Initialized in `main.go` with application
- **Graceful Shutdown**: Stops cleanly when server shuts down
- **Comprehensive Logging**: Tracks execution time and symbols refreshed

### Cron Schedule

```
"0 * * * *" = Every hour at minute 0
```

### Methods

#### `Start() error`
```go
// Starts the cron scheduler
// Schedules hourly price refresh
// Returns error if scheduling fails
```

#### `Stop()`
```go
// Gracefully stops all scheduled tasks
// Called during server shutdown
```

#### `ForceRefresh() int`
```go
// Manually triggers price refresh
// Useful for testing or admin operations
```

### Logs Example

```
INFO[2025-01-10 10:00:00] Starting hourly price refresh               
INFO[2025-01-10 10:00:01] Refreshed prices                            symbolsRefreshed=5
INFO[2025-01-10 10:00:01] Hourly price refresh completed              completedAt="2025-01-10T10:00:01Z" duration=1.234s symbolsRefreshed=5
```

---

## 3. Stock Adjustments

### Database Table: `stock_adjustments`

```sql
CREATE TABLE stock_adjustments (
    id SERIAL PRIMARY KEY,
    symbol VARCHAR(20) NOT NULL,
    factor NUMERIC(18,6) NOT NULL,
    adjustment_type VARCHAR(20) NOT NULL,
    effective_date TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CHECK (adjustment_type IN ('SPLIT', 'REVERSE_SPLIT', 'DIVIDEND', 'MERGER'))
);

CREATE INDEX idx_stock_adjustments_symbol ON stock_adjustments(symbol);
CREATE INDEX idx_stock_adjustments_effective_date ON stock_adjustments(effective_date);
```

### Model: `internal/models/models.go`

```go
type StockAdjustment struct {
    ID             uint           `gorm:"primaryKey"`
    Symbol         string         `gorm:"not null;index"`
    Factor         float64        `gorm:"type:numeric(18,6);not null"`
    AdjustmentType AdjustmentType `gorm:"type:varchar(20);not null"`
    EffectiveDate  time.Time      `gorm:"not null;index"`
    CreatedAt      time.Time
}
```

### Adjustment Types

| Type | Description | Factor Example |
|------|-------------|----------------|
| `SPLIT` | Stock split (e.g., 2-for-1) | 2.0 |
| `REVERSE_SPLIT` | Reverse split (e.g., 1-for-2) | 0.5 |
| `DIVIDEND` | Stock dividend | 1.1 |
| `MERGER` | Merger adjustment | varies |

### Logic: Stock Split Application

The `applyStockAdjustments` method applies all adjustments that occurred **after** the reward date:

```go
// Example: 2-for-1 split on 2025-01-15
// Reward received on 2025-01-10 with 1.25 shares
// When calculating historical INR or portfolio after 2025-01-15:
//   adjustedShares = 1.25 * 2.0 = 2.5 shares
```

### Usage in Historical Calculations

When calculating historical INR values or portfolio:

1. **Get all rewards** for the user
2. **Get all adjustments** ordered by effective date
3. **For each reward**, apply adjustments that occurred after the reward date
4. **Calculate value** using adjusted shares

### Example Scenario

```
User receives 1 share of RELIANCE on 2025-01-10
RELIANCE undergoes 2-for-1 split on 2025-01-15

Timeline:
- 2025-01-10: User has 1 share
- 2025-01-15: Split occurs (factor = 2.0)
- 2025-01-20: User effectively has 2 shares

GET /historical-inr/12:
- Date 2025-01-10: 1 share * price = INR value
- Date 2025-01-20: 2 shares * price = INR value (split applied)

GET /portfolio/12:
- Shows 2 shares of RELIANCE (split applied)
```

---

## 4. Reward Reversals

### Database Changes

Added to `rewards` table:

```sql
ALTER TABLE rewards 
ADD COLUMN reversed BOOLEAN NOT NULL DEFAULT FALSE,
ADD COLUMN reversed_at TIMESTAMP NULL;

CREATE INDEX idx_rewards_reversed ON rewards(reversed);
```

### Model Changes: `internal/models/models.go`

```go
type Reward struct {
    ID         uint
    UserID     string
    Symbol     string
    Shares     float64
    RewardedAt time.Time
    Reversed   bool       `gorm:"default:false;not null;index"`
    ReversedAt *time.Time `json:"reversed_at,omitempty"`
    CreatedAt  time.Time
    UpdatedAt  time.Time
    
    LedgerEntries []LedgerEntry
}
```

### Reversal Logic

The `ReverseReward` service method:

1. **Fetches the reward** and its ledger entries
2. **Checks if already reversed** (409 Conflict if yes)
3. **Creates opposite ledger entries**:
   - DEBIT → CREDIT
   - CREDIT → DEBIT
   - Same amount, currency, and ledger account
4. **Marks reward as reversed**
5. **Sets reversed_at timestamp**
6. **Never deletes any entries** (audit trail preserved)

### API Endpoint

**POST** `/reward/:rewardId/reverse`

#### Request

```http
POST /reward/1/reverse HTTP/1.1
Host: localhost:8080
```

#### Response (200 OK)

```json
{
  "rewardId": 1,
  "reversalLedger": [
    {
      "id": 7,
      "reward_id": 1,
      "user_id": "12",
      "symbol": "RELIANCE",
      "entry_type": "CREDIT",
      "amount": 1.25,
      "currency": "SHARES",
      "ledger_account": "STOCK_ASSET",
      "created_at": "2025-01-10T15:30:00Z"
    },
    {
      "id": 8,
      "reward_id": 1,
      "user_id": "12",
      "symbol": "RELIANCE",
      "entry_type": "DEBIT",
      "amount": 3162.5,
      "currency": "INR",
      "ledger_account": "CASH",
      "created_at": "2025-01-10T15:30:00Z"
    }
    // ... 4 more reversal entries (fees)
  ],
  "reversedAt": "2025-01-10T15:30:00Z"
}
```

#### Error Responses

**404 Not Found** - Reward doesn't exist
```json
{
  "error": "Not Found",
  "message": "reward with ID 1 not found"
}
```

**409 Conflict** - Already reversed
```json
{
  "error": "Conflict",
  "message": "reward with ID 1 is already reversed"
}
```

### Ledger Entry Example

**Original entries** (when reward created):
```
ID | Entry Type | Amount  | Currency | Account
1  | DEBIT      | 1.25    | SHARES   | STOCK_ASSET
2  | CREDIT     | 3162.5  | INR      | CASH
3  | CREDIT     | 20.0    | INR      | BROKERAGE_FEE
4  | CREDIT     | 10.0    | INR      | STT_FEE
5  | CREDIT     | 5.0     | INR      | GST_FEE
6  | CREDIT     | 2.0     | INR      | EXCHANGE_FEE
```

**Reversal entries** (when reward reversed):
```
ID | Entry Type | Amount  | Currency | Account
7  | CREDIT     | 1.25    | SHARES   | STOCK_ASSET      (opposite of #1)
8  | DEBIT      | 3162.5  | INR      | CASH             (opposite of #2)
9  | DEBIT      | 20.0    | INR      | BROKERAGE_FEE    (opposite of #3)
10 | DEBIT      | 10.0    | INR      | STT_FEE          (opposite of #4)
11 | DEBIT      | 5.0     | INR      | GST_FEE          (opposite of #5)
12 | DEBIT      | 2.0     | INR      | EXCHANGE_FEE     (opposite of #6)
```

**Result**: Net effect is zero, but full audit trail is preserved.

### Impact on Portfolio

After reversal, the reward's shares are effectively removed from the user's portfolio because:

- Original DEBIT of shares is cancelled by reversal CREDIT
- Original CREDIT of cash is cancelled by reversal DEBIT
- User's portfolio reflects the net effect (zero impact)

### Testing Reversals

```bash
# 1. Create a reward
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "12",
    "symbol": "RELIANCE",
    "shares": 1.25,
    "timestamp": "2025-01-10T10:00:00Z"
  }'

# Response includes reward ID (e.g., 1)

# 2. Verify portfolio
curl http://localhost:8080/portfolio/12

# 3. Reverse the reward
curl -X POST http://localhost:8080/reward/1/reverse

# 4. Verify portfolio again (reward should be reversed)
curl http://localhost:8080/portfolio/12

# 5. Try to reverse again (should fail with 409)
curl -X POST http://localhost:8080/reward/1/reverse
```

---

## Summary

All advanced features are production-ready with:

✅ **Price Caching** - Thread-safe, fallback logic, 95% API success simulation  
✅ **Hourly Cron** - Automatic price refresh every hour  
✅ **Stock Adjustments** - Supports splits, reverse splits, dividends, mergers  
✅ **Reward Reversals** - Creates opposite ledger entries, preserves audit trail  

These features ensure:
- **Reliability**: Cached prices prevent API failures from breaking the app
- **Accuracy**: Stock adjustments reflect real-world corporate actions
- **Compliance**: Reversals maintain complete audit trail (never delete)
- **Automation**: Cron job keeps prices fresh without manual intervention
