# POST /reward Endpoint Documentation

## Overview
Creates a new reward with stock shares and automatically generates ledger entries for the transaction including all fees.

## Endpoint
```
POST /reward
```

## Request

### Headers
```
Content-Type: application/json
```

### Body
```json
{
  "userId": "12",
  "symbol": "RELIANCE",
  "shares": 1.25,
  "timestamp": "2025-01-10T10:05:00Z"
}
```

### Parameters

| Field     | Type     | Required | Description                          |
|-----------|----------|----------|--------------------------------------|
| userId    | string   | Yes      | User identifier                      |
| symbol    | string   | Yes      | Stock symbol (e.g., RELIANCE, AAPL)  |
| shares    | number   | Yes      | Number of shares (must be > 0)       |
| timestamp | datetime | Yes      | Reward timestamp (ISO 8601 format)   |

### Validations

- `userId`: Cannot be empty
- `symbol`: Cannot be empty
- `shares`: Must be greater than 0
- `timestamp`: Cannot be in the future
- **Replay Attack Prevention**: Same userId + symbol + timestamp combination cannot be used twice

## Response

### Success Response (201 Created)

```json
{
  "reward": {
    "id": 1,
    "user_id": "12",
    "symbol": "RELIANCE",
    "shares": 1.25,
    "rewarded_at": "2025-01-10T10:05:00Z",
    "created_at": "2025-11-22T17:00:00Z",
    "updated_at": "2025-11-22T17:00:00Z"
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
      "created_at": "2025-11-22T17:00:00Z"
    },
    {
      "id": 2,
      "reward_id": 1,
      "user_id": "12",
      "symbol": "RELIANCE",
      "entry_type": "CREDIT",
      "amount": 3287.50,
      "currency": "INR",
      "ledger_account": "CASH",
      "created_at": "2025-11-22T17:00:00Z"
    },
    {
      "id": 3,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 20.00,
      "currency": "INR",
      "ledger_account": "BROKERAGE_FEE",
      "created_at": "2025-11-22T17:00:00Z"
    },
    {
      "id": 4,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 10.00,
      "currency": "INR",
      "ledger_account": "STT_FEE",
      "created_at": "2025-11-22T17:00:00Z"
    },
    {
      "id": 5,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 5.00,
      "currency": "INR",
      "ledger_account": "GST_FEE",
      "created_at": "2025-11-22T17:00:00Z"
    },
    {
      "id": 6,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 2.00,
      "currency": "INR",
      "ledger_account": "EXCHANGE_FEE",
      "created_at": "2025-11-22T17:00:00Z"
    }
  ],
  "totalFees": 37
}
```

### Error Responses

#### 400 Bad Request - Invalid Request
```json
{
  "error": "Invalid request",
  "message": "Key: 'CreateRewardRequest.Shares' Error:Field validation for 'Shares' failed on the 'gt' tag"
}
```

#### 400 Bad Request - Validation Error
```json
{
  "error": "Validation Error",
  "message": "shares must be greater than 0"
}
```

#### 409 Conflict - Duplicate/Replay Attack
```json
{
  "error": "Duplicate Request",
  "message": "duplicate reward detected: same userId, symbol, and timestamp already exists"
}
```

#### 500 Internal Server Error
```json
{
  "error": "Internal Server Error",
  "message": "Failed to create reward"
}
```

## Business Logic

### Flow
1. **Validation**: Validates all input fields
2. **Replay Attack Check**: Ensures no duplicate userId + symbol + timestamp
3. **Mock Price Lookup**: Gets random price for the symbol (100-5000 INR)
4. **Cost Calculation**: Calculates stock cost and total fees
5. **Transaction Start**: Begins database transaction
6. **Create Reward**: Inserts reward record
7. **Generate Ledger Entries**: Creates 6 ledger entries:
   - 1 DEBIT entry (stock asset in SHARES)
   - 5 CREDIT entries (cash + 4 fees in INR)
8. **Transaction Commit**: Commits all changes atomically

### Ledger Entries Generated

#### DEBIT Entry (1 entry)
- **STOCK_ASSET**: Number of shares (in SHARES currency)

#### CREDIT Entries (5 entries)
- **CASH**: Total amount = (share_price × shares) + total_fees (in INR)
- **BROKERAGE_FEE**: ₹20.00
- **STT_FEE**: ₹10.00
- **GST_FEE**: ₹5.00
- **EXCHANGE_FEE**: ₹2.00

**Total Fees**: ₹37.00

### Fee Structure

| Fee Type       | Amount |
|----------------|--------|
| Brokerage      | ₹20.00 |
| STT            | ₹10.00 |
| GST            | ₹5.00  |
| Exchange       | ₹2.00  |
| **Total Fees** | **₹37.00** |

### Mock Price Service

The endpoint uses a mock price service that generates random prices between ₹100 and ₹5000 for any symbol. In production, this would be replaced with actual market data API integration.

## Examples

### Example 1: Basic Reward Creation

**Request:**
```bash
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "12",
    "symbol": "RELIANCE",
    "shares": 1.25,
    "timestamp": "2025-01-10T10:05:00Z"
  }'
```

**Response:** 201 Created (see success response above)

### Example 2: Multiple Shares

**Request:**
```json
{
  "userId": "user456",
  "symbol": "TCS",
  "shares": 5.0,
  "timestamp": "2025-01-15T14:30:00Z"
}
```

### Example 3: Fractional Shares

**Request:**
```json
{
  "userId": "user789",
  "symbol": "INFY",
  "shares": 0.5,
  "timestamp": "2025-01-20T09:15:00Z"
}
```

### Example 4: Replay Attack Prevention

**First Request:**
```json
{
  "userId": "12",
  "symbol": "AAPL",
  "shares": 2.0,
  "timestamp": "2025-01-25T10:00:00Z"
}
```
Response: 201 Created ✓

**Second Request (Same data):**
```json
{
  "userId": "12",
  "symbol": "AAPL",
  "shares": 2.0,
  "timestamp": "2025-01-25T10:00:00Z"
}
```
Response: 409 Conflict ✗
```json
{
  "error": "Duplicate Request",
  "message": "duplicate reward detected: same userId, symbol, and timestamp already exists"
}
```

## Logging

All operations are logged using Logrus with structured fields:

- Request received
- Validation results
- Price lookup
- Cost calculations
- Reward creation
- Ledger entry creation
- Success/failure status

## Transaction Safety

- All database operations are wrapped in a transaction
- If any operation fails, entire transaction is rolled back
- Ensures data consistency (reward + ledger entries created atomically)

## Testing

Use the Postman collection at `postman/Stocky.postman_collection.json` which includes a pre-configured request for this endpoint.

## Notes

- The `symbol` field in ledger entries is nullable for fee entries (only present for stock entries)
- The `reward_id` links ledger entries back to the reward
- Foreign key constraints ensure referential integrity
- Timestamps are stored in UTC
- All monetary amounts use NUMERIC type for precision
