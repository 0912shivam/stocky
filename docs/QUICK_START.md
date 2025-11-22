# Quick Start Guide - POST /reward Endpoint

## Prerequisites
✓ PostgreSQL running with database `assignment`
✓ Go installed and in PATH

## Start Server

```powershell
# Navigate to project
cd "C:\Users\sharm\OneDrive\Documents\Desktop\Stocky"

# Add Go to PATH (if not permanent)
$env:PATH += ";C:\Program Files\Go\bin"

# Run server
go run cmd/server/main.go
```

**Expected Output:**
```
INFO[...] Starting Stocky application...
INFO[...] Configuration loaded successfully
INFO[...] Connecting to database...
INFO[...] Database connection established successfully
INFO[...] Running database migrations...
INFO[...] Database migrations completed successfully
INFO[...] Checking enum types (using VARCHAR implementation)...
INFO[...] Enum type constraints checked/created successfully
INFO[...] Server starting on port 8080
```

## Test Endpoint

### Option 1: Using curl

```bash
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d "{\"userId\": \"12\", \"symbol\": \"RELIANCE\", \"shares\": 1.25, \"timestamp\": \"2025-01-10T10:05:00Z\"}"
```

### Option 2: Using PowerShell

```powershell
$body = @{
    userId = "12"
    symbol = "RELIANCE"
    shares = 1.25
    timestamp = "2025-01-10T10:05:00Z"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/reward" -Method Post -Body $body -ContentType "application/json"
```

### Option 3: Using Postman

1. Import collection from `postman/Stocky.postman_collection.json`
2. Select "Create Reward" request
3. Click "Send"

## Expected Response

```json
{
  "reward": {
    "id": 1,
    "user_id": "12",
    "symbol": "RELIANCE",
    "shares": 1.25,
    "rewarded_at": "2025-01-10T10:05:00Z",
    "created_at": "2025-11-22T...",
    "updated_at": "2025-11-22T..."
  },
  "ledger": [
    {
      "id": 1,
      "reward_id": 1,
      "user_id": "12",
      "symbol": "RELIANCE",
      "entry_type": "DEBIT",
      "amount": 1.25,
      "currency": "SHARES",
      "ledger_account": "STOCK_ASSET",
      "created_at": "2025-11-22T..."
    },
    {
      "id": 2,
      "reward_id": 1,
      "user_id": "12",
      "symbol": "RELIANCE",
      "entry_type": "CREDIT",
      "amount": 3287.5,
      "currency": "INR",
      "ledger_account": "CASH",
      "created_at": "2025-11-22T..."
    },
    {
      "id": 3,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 20,
      "currency": "INR",
      "ledger_account": "BROKERAGE_FEE",
      "created_at": "2025-11-22T..."
    },
    {
      "id": 4,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 10,
      "currency": "INR",
      "ledger_account": "STT_FEE",
      "created_at": "2025-11-22T..."
    },
    {
      "id": 5,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 5,
      "currency": "INR",
      "ledger_account": "GST_FEE",
      "created_at": "2025-11-22T..."
    },
    {
      "id": 6,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 2,
      "currency": "INR",
      "ledger_account": "EXCHANGE_FEE",
      "created_at": "2025-11-22T..."
    }
  ],
  "totalFees": 37
}
```

## Verify in Database

```sql
-- Check the reward
SELECT * FROM rewards WHERE user_id = '12';

-- Check ledger entries
SELECT * FROM ledger_entries WHERE user_id = '12';

-- Check fees breakdown
SELECT ledger_account, amount 
FROM ledger_entries 
WHERE user_id = '12' AND currency = 'INR';
```

## Test Replay Attack Prevention

Run the same request twice:

**First Request:** ✓ 201 Created  
**Second Request:** ✗ 409 Conflict

```json
{
  "error": "Duplicate Request",
  "message": "duplicate reward detected: same userId, symbol, and timestamp already exists"
}
```

## Check Logs

Server logs show detailed information:
```
INFO[...] POST /reward - Create reward request received
INFO[...] Processing create reward request userId=12 symbol=RELIANCE shares=1.25 timestamp=2025-01-10 10:05:00 +0000 UTC
INFO[...] Creating reward userId=12 symbol=RELIANCE shares=1.25 timestamp=2025-01-10 10:05:00 +0000 UTC
INFO[...] Generated mock price price=2600.00 symbol=RELIANCE
INFO[...] Calculated costs sharePrice=2600 stockCost=3250 totalFees=37 totalCashNeeded=3287
INFO[...] Reward created successfully rewardId=1
INFO[...] All ledger entries created successfully entriesCount=6
INFO[...] Reward and ledger entries created successfully
INFO[...] Reward created successfully entries=6 rewardId=1 totalFees=37
INFO[...] HTTP Request client_ip=::1 duration=45.2345ms method=POST path=/reward status=201 user_agent=...
```

## Troubleshooting

### Database Connection Failed
- Check PostgreSQL is running
- Verify database `assignment` exists
- Check credentials in `.env` file

### Port 8080 Already in Use
- Change `PORT` in `.env` file
- Restart the server

### Tests Failing
```bash
go test ./... -v
```
All tests should pass (10/10)

## Next Steps

✓ Endpoint is ready to use!
✓ Add more test cases
✓ Integrate with frontend
✓ Add authentication
✓ Deploy to production

## Documentation

- **API Docs:** `API_REWARD_ENDPOINT.md`
- **Implementation:** `REWARD_ENDPOINT_SUMMARY.md`
- **Models:** `MODELS_REFERENCE.md`
- **Database:** `IMPLEMENTATION_SUMMARY.md`
