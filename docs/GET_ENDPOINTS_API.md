# GET Endpoints API Documentation

## Overview
This document describes the four GET endpoints for retrieving reward and portfolio information.

---

## 1. GET /today-stocks/:userId

### Description
Returns all rewards for a user that were created today.

### URL
```
GET /today-stocks/:userId
```

### Path Parameters
| Parameter | Type   | Required | Description |
|-----------|--------|----------|-------------|
| userId    | string | Yes      | User identifier |

### Response (200 OK)
```json
[
  {
    "id": 1,
    "symbol": "RELIANCE",
    "shares": 1.25,
    "rewardedAt": "2025-11-22T10:05:00Z"
  },
  {
    "id": 2,
    "symbol": "TCS",
    "shares": 2.5,
    "rewardedAt": "2025-11-22T14:30:00Z"
  }
]
```

### Response Fields
| Field      | Type     | Description                          |
|------------|----------|--------------------------------------|
| id         | integer  | Reward ID                            |
| symbol     | string   | Stock symbol                         |
| shares     | number   | Number of shares (rounded to 6 decimals) |
| rewardedAt | datetime | When the reward was given            |

### Example
```bash
curl http://localhost:8080/today-stocks/12
```

### Notes
- Returns rewards where `rewarded_at` is within today (00:00:00 to 23:59:59)
- Shares are rounded to 6 decimal places
- Results are ordered by `rewardedAt` DESC

---

## 2. GET /historical-inr/:userId

### Description
Returns historical INR values grouped by date. For each past date, groups rewards by symbol, sums shares, fetches random price, and computes total INR value.

### URL
```
GET /historical-inr/:userId
```

### Path Parameters
| Parameter | Type   | Required | Description |
|-----------|--------|----------|-------------|
| userId    | string | Yes      | User identifier |

### Response (200 OK)
```json
[
  {
    "date": "2025-01-10",
    "inrValue": 5437.2500
  },
  {
    "date": "2025-01-15",
    "inrValue": 8925.7800
  },
  {
    "date": "2025-01-20",
    "inrValue": 12350.5000
  }
]
```

### Response Fields
| Field    | Type   | Description                          |
|----------|--------|--------------------------------------|
| date     | string | Date in YYYY-MM-DD format            |
| inrValue | number | Total INR value (rounded to 4 decimals) |

### Calculation Logic
For each date:
1. Group all rewards by symbol
2. Sum shares for each symbol
3. Get random price for each symbol
4. Calculate INR: `shares × price`
5. Sum all symbol INR values

### Example
```bash
curl http://localhost:8080/historical-inr/12
```

### Notes
- Results sorted by date (ascending)
- INR values rounded to 4 decimal places
- Uses mock random price service for each symbol

---

## 3. GET /stats/:userId

### Description
Returns statistics including today's rewards by symbol and current portfolio value.

### URL
```
GET /stats/:userId
```

### Path Parameters
| Parameter | Type   | Required | Description |
|-----------|--------|----------|-------------|
| userId    | string | Yes      | User identifier |

### Response (200 OK)
```json
{
  "today": {
    "RELIANCE": 2.5,
    "TCS": 1.0,
    "INFY": 3.25
  },
  "currentPortfolioValue": 19555.5500
}
```

### Response Fields
| Field                 | Type   | Description                                    |
|-----------------------|--------|------------------------------------------------|
| today                 | object | Map of symbol to total shares received today   |
| currentPortfolioValue | number | Total portfolio value in INR (4 decimals)      |

### Calculation Logic

**today:**
- Groups today's rewards by symbol
- Sums shares for each symbol
- Rounds to 6 decimal places

**currentPortfolioValue:**
1. Get all rewards (all time) for user
2. Group by symbol and sum shares
3. For each symbol: `shares × currentPrice`
4. Sum all symbol values
5. Round to 4 decimal places

### Example
```bash
curl http://localhost:8080/stats/12
```

### Notes
- Today's date range: 00:00:00 to 23:59:59
- Portfolio value uses current (random) prices
- Empty `today` object if no rewards today

---

## 4. GET /portfolio/:userId

### Description
Returns the complete portfolio with current prices and INR values for each holding.

### URL
```
GET /portfolio/:userId
```

### Path Parameters
| Parameter | Type   | Required | Description |
|-----------|--------|----------|-------------|
| userId    | string | Yes      | User identifier |

### Response (200 OK)
```json
[
  {
    "symbol": "INFY",
    "shares": 3.250000,
    "currentPrice": 1450.7500,
    "inrValue": 4714.9375
  },
  {
    "symbol": "RELIANCE",
    "shares": 5.750000,
    "currentPrice": 2450.5500,
    "inrValue": 14096.6625
  },
  {
    "symbol": "TCS",
    "shares": 1.000000,
    "currentPrice": 3500.2500,
    "inrValue": 3500.2500
  }
]
```

### Response Fields
| Field        | Type   | Description                              |
|--------------|--------|------------------------------------------|
| symbol       | string | Stock symbol                             |
| shares       | number | Total shares owned (6 decimals)          |
| currentPrice | number | Current price per share (4 decimals)     |
| inrValue     | number | Total value: shares × price (4 decimals) |

### Calculation Logic
1. Get all rewards for user (all time)
2. Group by symbol and sum shares
3. For each symbol:
   - Get current random price
   - Calculate: `inrValue = shares × currentPrice`
   - Round shares to 6 decimals
   - Round price and value to 4 decimals

### Example
```bash
curl http://localhost:8080/portfolio/12
```

### Notes
- Results sorted alphabetically by symbol
- All numeric values properly rounded
- Uses mock random price service

---

## Error Responses

All endpoints return consistent error responses:

### 500 Internal Server Error
```json
{
  "error": "Internal Server Error",
  "message": "Failed to fetch user portfolio"
}
```

---

## Rounding Specifications

| Field Type      | Decimal Places | Example       |
|-----------------|----------------|---------------|
| Shares          | 6              | 1.250000      |
| INR Values      | 4              | 14096.6625    |
| Prices          | 4              | 2450.5500     |

---

## Examples with curl

### Get Today's Stocks
```bash
curl http://localhost:8080/today-stocks/12
```

### Get Historical INR
```bash
curl http://localhost:8080/historical-inr/12
```

### Get Stats
```bash
curl http://localhost:8080/stats/12
```

### Get Portfolio
```bash
curl http://localhost:8080/portfolio/12
```

---

## Examples with PowerShell

### Get Today's Stocks
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/today-stocks/12" -Method Get
```

### Get Historical INR
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/historical-inr/12" -Method Get
```

### Get Stats
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/stats/12" -Method Get
```

### Get Portfolio
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/portfolio/12" -Method Get
```

---

## Logging

All endpoints log comprehensive information using Logrus:

- Request received with userId
- Processing details
- Result counts (items, symbols, etc.)
- Calculation details (debug level)
- Any errors encountered

Example log output:
```
INFO[...] GET /today-stocks/:userId - Request received userId=12
INFO[...] Fetching today's rewards userId=12
INFO[...] Fetched today's rewards count=3
INFO[...] Today's rewards fetched successfully count=3 userId=12
INFO[...] HTTP Request client_ip=::1 duration=15.234ms method=GET path=/today-stocks/12 status=200
```

---

## Mock Price Service

All endpoints use the mock price service (`GetRandomPrice`) which:
- Returns random prices between ₹100 and ₹5000
- Different price each call (randomized)
- Logged with symbol and price
- In production, would be replaced with real market data API

---

## Testing

Use the Postman collection at `postman/Stocky.postman_collection.json` which includes pre-configured requests for all endpoints.

### Collection Variables
- `base_url`: http://localhost:8080
- `userId`: 12

---

## Data Flow

### Today Stocks Flow
1. Parse userId from URL
2. Calculate today's date range
3. Query rewards table
4. Round shares to 6 decimals
5. Return array sorted by time

### Historical INR Flow
1. Parse userId from URL
2. Fetch all rewards for user
3. Group by date → symbol → sum shares
4. For each date:
   - For each symbol: get price, calculate INR
   - Sum all symbol INR values
5. Sort by date, return array

### Stats Flow
1. Parse userId from URL
2. **Today's rewards:**
   - Query today's rewards
   - Group by symbol, sum shares
3. **Portfolio value:**
   - Query all rewards
   - Group by symbol, sum shares
   - Calculate: shares × currentPrice
   - Sum all values
4. Return combined response

### Portfolio Flow
1. Parse userId from URL
2. Fetch all rewards for user
3. Group by symbol, sum shares
4. For each symbol:
   - Get current price
   - Calculate INR value
   - Round all values
5. Sort by symbol, return array

---

## Performance Considerations

- All queries use indexed fields (`user_id`)
- Results cached in memory during calculation
- Sorting done in-memory (small datasets)
- For large datasets, consider:
  - Database-level grouping
  - Pagination
  - Caching strategies
  - Materialized views

---

## Summary

| Endpoint               | Purpose                          | Returns              |
|------------------------|----------------------------------|----------------------|
| GET /today-stocks/:id  | Today's reward events            | Array of rewards     |
| GET /historical-inr/:id| Historical INR by date           | Array of date/value  |
| GET /stats/:id         | Today + portfolio value          | Stats object         |
| GET /portfolio/:id     | Complete portfolio holdings      | Array of holdings    |

All endpoints:
- ✅ Use services + handlers pattern
- ✅ Use random price service
- ✅ Round INR to 4 decimals
- ✅ Round shares to 6 decimals
- ✅ Comprehensive Logrus logging
- ✅ Consistent error handling
- ✅ Documented in Postman collection
