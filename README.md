# Stocky - Stock Reward Management System

A production-ready Golang REST API for managing stock rewards with comprehensive ledger tracking, price caching, stock adjustments, and reward reversals.

## Overview

Stocky is an enterprise-grade stock reward management system built with Go, designed to handle stock-based employee rewards and compensation. The system implements double-entry bookkeeping, automatic fee calculations, replay attack prevention, and advanced features like stock split adjustments and reward reversals.

### Key Capabilities

- **Reward Creation**: Grant stock rewards to users with automatic ledger generation
- **Portfolio Management**: Track user holdings with real-time price updates
- **Historical Analysis**: View INR values of holdings grouped by date
- **Corporate Actions**: Handle stock splits, reverse splits, dividends, and mergers
- **Audit Trail**: Complete transaction history with reversal support (never deletes data)
- **Price Intelligence**: Thread-safe caching with fallback mechanisms
- **Automated Tasks**: Hourly price refresh via cron scheduler

## Features

### Core Features
✅ **Reward Management** - Create stock rewards with automatic ledger generation  
✅ **Replay Attack Prevention** - Unique constraint on userId + symbol + timestamp  
✅ **Double-Entry Ledger** - Complete accounting for each reward (6 ledger entries)  
✅ **Portfolio Tracking** - Real-time portfolio valuation with current prices  
✅ **Historical Analysis** - INR value tracking grouped by date  
✅ **Statistics Dashboard** - Today's rewards summary + portfolio value  

### Advanced Features
✅ **Price Caching** - Thread-safe memory cache with fallback logic  
✅ **Hourly Cron Job** - Automatic price refresh every hour  
✅ **Stock Adjustments** - Support for splits, reverse splits, dividends, mergers  
✅ **Reward Reversals** - Create opposite ledger entries (never delete)  

## Tech Stack

| Component | Technology | Version | Purpose |
|-----------|-----------|---------|---------|
| Language | Go | 1.21+ | High-performance backend language |
| Web Framework | Gin | 1.9.1 | HTTP routing and middleware |
| ORM | GORM | 1.25.5 | Database abstraction and migrations |
| Database | PostgreSQL | 14+ | ACID-compliant relational database |
| Logger | Logrus | 1.9.3 | Structured logging with fields |
| Scheduler | robfig/cron | 3.0.1 | Cron-style job scheduling |
| Environment | godotenv | 1.5.1 | Environment variable management |

## Architecture

### System Design

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │ HTTP/JSON
       ▼
┌─────────────────────────────────────────┐
│           Gin Web Server                │
│  ┌─────────────────────────────────┐   │
│  │     Middleware Layer            │   │
│  │  - Logging (Logrus)             │   │
│  │  - Recovery                     │   │
│  └─────────────────────────────────┘   │
│                 │                       │
│  ┌──────────────▼──────────────────┐   │
│  │        Routes Layer             │   │
│  │  - Health Check                 │   │
│  │  - Reward Endpoints             │   │
│  └──────────────┬──────────────────┘   │
│                 │                       │
│  ┌──────────────▼──────────────────┐   │
│  │       Handlers Layer            │   │
│  │  - Request Validation           │   │
│  │  - Response Formatting          │   │
│  └──────────────┬──────────────────┘   │
│                 │                       │
│  ┌──────────────▼──────────────────┐   │
│  │      Services Layer             │   │
│  │  - RewardService                │   │
│  │  - PriceService (Cache)         │   │
│  │  - CronService                  │   │
│  └──────────────┬──────────────────┘   │
│                 │                       │
│  ┌──────────────▼──────────────────┐   │
│  │        Models Layer             │   │
│  │  - Reward                       │   │
│  │  - LedgerEntry                  │   │
│  │  - StockAdjustment              │   │
│  └──────────────┬──────────────────┘   │
└──────────────────┼──────────────────────┘
                   │ GORM ORM
                   ▼
       ┌────────────────────┐
       │   PostgreSQL DB    │
       │  - rewards         │
       │  - ledger_entries  │
       │  - stock_adjustments│
       └────────────────────┘

       ┌────────────────────┐
       │   Cron Scheduler   │
       │  (Hourly Refresh)  │
       └────────────────────┘
```

### Data Flow: Creating a Reward

```
1. Client sends POST /reward
   ↓
2. Handler validates request
   ↓
3. Service checks replay attack (same userId+symbol+timestamp)
   ↓
4. Service begins database transaction
   ↓
5. Create Reward record
   ↓
6. Generate 6 Ledger Entries:
   - DEBIT: Stock Asset (shares)
   - CREDIT: Cash (total cost)
   - CREDIT: Brokerage Fee (₹20)
   - CREDIT: STT Fee (₹10)
   - CREDIT: GST Fee (₹5)
   - CREDIT: Exchange Fee (₹2)
   ↓
7. Commit transaction
   ↓
8. Return reward + ledger entries
```

### Concurrency Model

- **Price Cache**: Thread-safe with `sync.RWMutex` (multiple readers, single writer)
- **Database**: Connection pooling (10 idle, 100 max connections)
- **Cron Jobs**: Non-blocking background execution
- **Graceful Shutdown**: Waits for active requests before closing

## Database Schema

### Tables

#### 1. rewards
Stores user reward information with stock shares.

| Column      | Type           | Constraints           |
|-------------|----------------|-----------------------|
| id          | SERIAL         | PRIMARY KEY           |
| user_id     | VARCHAR(255)   | NOT NULL, INDEXED     |
| symbol      | VARCHAR(255)   | NOT NULL, INDEXED     |
| shares      | NUMERIC(18,6)  | NOT NULL              |
| rewarded_at | TIMESTAMP      | NOT NULL              |
| reversed    | BOOLEAN        | DEFAULT FALSE, INDEXED|
| reversed_at | TIMESTAMP      | NULLABLE              |
| created_at  | TIMESTAMP      | AUTO                  |
| updated_at  | TIMESTAMP      | AUTO                  |

#### 2. ledger_entries
Stores accounting ledger entries with double-entry bookkeeping support.

| Column         | Type          | Constraints                    |
|----------------|---------------|--------------------------------|
| id             | SERIAL        | PRIMARY KEY                    |
| reward_id      | INTEGER       | FK to rewards.id (nullable)    |
| user_id        | VARCHAR(255)  | NOT NULL, INDEXED              |
| symbol         | VARCHAR(255)  | NULLABLE, INDEXED              |
| entry_type     | VARCHAR(10)   | ENUM: DEBIT, CREDIT            |
| amount         | NUMERIC(18,4) | NOT NULL                       |
| currency       | VARCHAR(10)   | ENUM: INR, SHARES              |
| ledger_account | VARCHAR(20)   | ENUM (see below), INDEXED      |
| created_at     | TIMESTAMP     | AUTO                           |

**Ledger Account Types:**
- `STOCK_ASSET` - Stock holdings
- `CASH` - Cash account
- `BROKERAGE_FEE` - Brokerage charges
- `STT_FEE` - Securities Transaction Tax
- `GST_FEE` - Goods and Services Tax
- `EXCHANGE_FEE` - Exchange charges

#### 3. stock_adjustments
Stores stock split, dividend, and merger adjustments.

| Column          | Type          | Constraints                   |
|-----------------|---------------|-------------------------------|
| id              | SERIAL        | PRIMARY KEY                   |
| symbol          | VARCHAR(20)   | NOT NULL, INDEXED             |
| factor          | NUMERIC(18,6) | NOT NULL                      |
| adjustment_type | VARCHAR(20)   | ENUM (see below)              |
| effective_date  | TIMESTAMP     | NOT NULL, INDEXED             |
| created_at      | TIMESTAMP     | AUTO                          |

**Adjustment Types:**
- `SPLIT` - Stock split (e.g., 2-for-1)
- `REVERSE_SPLIT` - Reverse split (e.g., 1-for-2)
- `DIVIDEND` - Stock dividend
- `MERGER` - Merger adjustment

### Database Schema Diagram

```
┌─────────────────────────────────────────────────────┐
│                    rewards                          │
├─────────────────────────────────────────────────────┤
│ PK │ id          SERIAL                             │
│    │ user_id     VARCHAR(255)  NOT NULL, INDEXED    │
│    │ symbol      VARCHAR(255)  NOT NULL, INDEXED    │
│    │ shares      NUMERIC(18,6) NOT NULL             │
│    │ rewarded_at TIMESTAMP     NOT NULL             │
│    │ reversed    BOOLEAN       DEFAULT FALSE        │
│    │ reversed_at TIMESTAMP     NULL                 │
│    │ created_at  TIMESTAMP                          │
│    │ updated_at  TIMESTAMP                          │
└────┬────────────────────────────────────────────────┘
     │
     │ 1:N (CASCADE)
     │
     ▼
┌─────────────────────────────────────────────────────┐
│                ledger_entries                       │
├─────────────────────────────────────────────────────┤
│ PK │ id             SERIAL                          │
│ FK │ reward_id      INTEGER    NULLABLE, INDEXED    │
│    │ user_id        VARCHAR(255) NOT NULL, INDEXED  │
│    │ symbol         VARCHAR(255) NULLABLE, INDEXED  │
│    │ entry_type     VARCHAR(10)  CHECK(ENUM)        │
│    │ amount         NUMERIC(18,4) NOT NULL          │
│    │ currency       VARCHAR(10)  CHECK(ENUM)        │
│    │ ledger_account VARCHAR(20)  CHECK(ENUM)        │
│    │ created_at     TIMESTAMP                       │
└─────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────┐
│              stock_adjustments                      │
├─────────────────────────────────────────────────────┤
│ PK │ id              SERIAL                         │
│    │ symbol          VARCHAR(20)  NOT NULL, INDEXED │
│    │ factor          NUMERIC(18,6) NOT NULL         │
│    │ adjustment_type VARCHAR(20)  CHECK(ENUM)       │
│    │ effective_date  TIMESTAMP    NOT NULL, INDEXED │
│    │ created_at      TIMESTAMP                      │
└─────────────────────────────────────────────────────┘

INDEXES:
- rewards: (user_id), (symbol), (reversed)
- ledger_entries: (reward_id), (user_id), (symbol), (ledger_account)
- stock_adjustments: (symbol), (effective_date)

CONSTRAINTS:
- UNIQUE(user_id, symbol, rewarded_at) on rewards (replay prevention)
- CHECK(entry_type IN ('DEBIT', 'CREDIT'))
- CHECK(currency IN ('INR', 'SHARES'))
- CHECK(ledger_account IN ('STOCK_ASSET', 'CASH', 'BROKERAGE_FEE', 'STT_FEE', 'GST_FEE', 'EXCHANGE_FEE'))
- CHECK(adjustment_type IN ('SPLIT', 'REVERSE_SPLIT', 'DIVIDEND', 'MERGER'))
```

### Relationships
- `ledger_entries.reward_id` → `rewards.id` (CASCADE on UPDATE/DELETE)
- Stock adjustments are applied dynamically in queries (no FK relationship)

## Folder Structure

```
Stocky/
├── cmd/
│   └── server/
│       └── main.go                      # Application entry point with graceful shutdown
│
├── internal/
│   ├── config/
│   │   └── config.go                    # Environment configuration loader
│   │
│   ├── db/
│   │   ├── db.go                        # Database connection & pooling
│   │   └── migrations.go                # GORM AutoMigrate + CHECK constraints
│   │
│   ├── models/
│   │   ├── models.go                    # Database models with GORM tags
│   │   │                                  - Reward (with reversal support)
│   │   │                                  - LedgerEntry (double-entry bookkeeping)
│   │   │                                  - StockAdjustment (splits, dividends)
│   │   │                                  - Custom ENUM types (EntryType, Currency, etc.)
│   │   └── models_test.go               # ENUM validation tests
│   │
│   ├── services/
│   │   ├── reward_service.go            # Core business logic
│   │   │                                  - CreateReward (with ledger generation)
│   │   │                                  - ReverseReward (opposite entries)
│   │   │                                  - GetTodayRewards
│   │   │                                  - GetHistoricalINR (with split adjustments)
│   │   │                                  - GetStats
│   │   │                                  - GetPortfolio (with split adjustments)
│   │   ├── price_service.go             # Price caching & mock API
│   │   │                                  - Thread-safe cache with RWMutex
│   │   │                                  - Fallback logic (95% success rate)
│   │   │                                  - RefreshAllPrices
│   │   ├── cron_service.go              # Scheduled tasks
│   │   │                                  - Hourly price refresh
│   │   │                                  - Comprehensive logging
│   │   └── services_test.go             # Business logic tests
│   │
│   ├── handlers/
│   │   ├── health.go                    # Health check endpoint
│   │   └── reward_handler.go            # HTTP request handlers
│   │                                      - CreateReward (POST /reward)
│   │                                      - ReverseReward (POST /reward/:id/reverse)
│   │                                      - GetTodayStocks (GET /today-stocks/:userId)
│   │                                      - GetHistoricalINR (GET /historical-inr/:userId)
│   │                                      - GetStats (GET /stats/:userId)
│   │                                      - GetPortfolio (GET /portfolio/:userId)
│   │
│   ├── routes/
│   │   └── routes.go                    # Route registration
│   │
│   └── utils/                           # Utility functions (future use)
│
├── docs/
│   ├── API_REWARD_ENDPOINT.md           # POST /reward documentation
│   ├── GET_ENDPOINTS_API.md             # GET endpoints documentation
│   ├── MODELS_REFERENCE.md              # Database schema reference
│   ├── ADVANCED_FEATURES.md             # Price cache, cron, splits, reversals
│   └── STOCK_ADJUSTMENTS_HOWTO.md       # How to insert stock adjustments
│
├── postman/
│   └── Stocky.postman_collection.json   # API collection (7 endpoints)
│
├── bin/
│   └── stocky.exe                       # Compiled binary (Windows)
│
├── .env                                 # Environment variables (not in git)
├── .gitignore                           # Git ignore rules
├── go.mod                               # Go module dependencies
├── go.sum                               # Dependency checksums
└── README.md                            # This file
```

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Postman (optional, for API testing)

## How to Run

### Prerequisites

Before you begin, ensure you have:

- **Go 1.21+** installed ([Download](https://golang.org/dl/))
- **PostgreSQL 14+** installed and running
- **Git** (for cloning the repository)

### Step 1: Clone Repository

```bash
git clone <repository-url>
cd Stocky
```

### Step 2: Set Up Database

1. **Start PostgreSQL**:
   ```bash
   # Windows (if installed as service)
   net start postgresql-x64-14
   
   # Linux/Mac
   sudo systemctl start postgresql
   ```

2. **Create Database**:
   ```bash
   psql -U postgres
   ```
   
   ```sql
   CREATE DATABASE assignment;
   \q
   ```

### Step 3: Configure Environment

The `.env` file should already exist with these defaults:

```env
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=assignment
```

**Update if needed** (especially `DB_PASSWORD`).

### Step 4: Install Dependencies

```bash
go mod download
```

### Step 5: Build Application

```bash
go build -o bin/stocky.exe cmd/server/main.go
```

### Step 6: Run Application

```bash
# Run directly
go run cmd/server/main.go

# Or run compiled binary
./bin/stocky.exe
```

### Step 7: Verify Server

```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "ok",
  "timestamp": "2025-11-22T10:00:00Z"
}
```

### Server Logs

You should see:

```
INFO[2025-11-22 10:00:00] Starting Stocky application...
INFO[2025-11-22 10:00:00] Database connection established
INFO[2025-11-22 10:00:00] Running database migrations...
INFO[2025-11-22 10:00:00] Database migrations completed successfully
INFO[2025-11-22 10:00:00] Checking enum types (using VARCHAR implementation)...
INFO[2025-11-22 10:00:00] Enum type constraints checked/created successfully
INFO[2025-11-22 10:00:00] Starting cron service...
INFO[2025-11-22 10:00:00] Scheduled hourly price refresh job
INFO[2025-11-22 10:00:00] Cron service started successfully
INFO[2025-11-22 10:00:00] Server starting on port 8080
```

## Migration Guide

### Automatic Migrations (Recommended)

The application uses GORM AutoMigrate, which runs automatically on startup:

**What it does:**
- ✅ Creates missing tables
- ✅ Adds missing columns
- ✅ Creates indexes
- ✅ Sets up foreign keys
- ✅ Adds CHECK constraints for ENUMs
- ❌ Does NOT delete columns (safe for existing data)

**Tables Created:**
1. `rewards` - Stock reward records
2. `ledger_entries` - Double-entry ledger
3. `stock_adjustments` - Stock splits and corporate actions

**No manual SQL required!**

### Manual Migration (Advanced)

If you prefer manual control:

1. **Disable AutoMigrate** (comment out in `cmd/server/main.go`):
   ```go
   // if err := db.Migrate(); err != nil {
   //     log.Fatalf("Failed to run database migrations: %v", err)
   // }
   ```

2. **Run SQL manually**:
   ```sql
   -- Create rewards table
   CREATE TABLE rewards (
       id SERIAL PRIMARY KEY,
       user_id VARCHAR(255) NOT NULL,
       symbol VARCHAR(255) NOT NULL,
       shares NUMERIC(18,6) NOT NULL,
       rewarded_at TIMESTAMP NOT NULL,
       reversed BOOLEAN NOT NULL DEFAULT FALSE,
       reversed_at TIMESTAMP,
       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
       updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
       UNIQUE(user_id, symbol, rewarded_at)
   );
   
   CREATE INDEX idx_rewards_user_id ON rewards(user_id);
   CREATE INDEX idx_rewards_symbol ON rewards(symbol);
   CREATE INDEX idx_rewards_reversed ON rewards(reversed);
   
   -- Create ledger_entries table
   CREATE TABLE ledger_entries (
       id SERIAL PRIMARY KEY,
       reward_id INTEGER REFERENCES rewards(id) ON UPDATE CASCADE ON DELETE CASCADE,
       user_id VARCHAR(255) NOT NULL,
       symbol VARCHAR(255),
       entry_type VARCHAR(10) NOT NULL CHECK (entry_type IN ('DEBIT', 'CREDIT')),
       amount NUMERIC(18,4) NOT NULL,
       currency VARCHAR(10) NOT NULL CHECK (currency IN ('INR', 'SHARES')),
       ledger_account VARCHAR(20) NOT NULL CHECK (ledger_account IN 
           ('STOCK_ASSET', 'CASH', 'BROKERAGE_FEE', 'STT_FEE', 'GST_FEE', 'EXCHANGE_FEE')),
       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
   );
   
   CREATE INDEX idx_ledger_entries_reward_id ON ledger_entries(reward_id);
   CREATE INDEX idx_ledger_entries_user_id ON ledger_entries(user_id);
   CREATE INDEX idx_ledger_entries_symbol ON ledger_entries(symbol);
   CREATE INDEX idx_ledger_entries_ledger_account ON ledger_entries(ledger_account);
   
   -- Create stock_adjustments table
   CREATE TABLE stock_adjustments (
       id SERIAL PRIMARY KEY,
       symbol VARCHAR(20) NOT NULL,
       factor NUMERIC(18,6) NOT NULL,
       adjustment_type VARCHAR(20) NOT NULL CHECK (adjustment_type IN 
           ('SPLIT', 'REVERSE_SPLIT', 'DIVIDEND', 'MERGER')),
       effective_date TIMESTAMP NOT NULL,
       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
   );
   
   CREATE INDEX idx_stock_adjustments_symbol ON stock_adjustments(symbol);
   CREATE INDEX idx_stock_adjustments_effective_date ON stock_adjustments(effective_date);
   ```

### Database Rollback

To reset the database:

```sql
DROP TABLE IF EXISTS ledger_entries CASCADE;
DROP TABLE IF EXISTS rewards CASCADE;
DROP TABLE IF EXISTS stock_adjustments CASCADE;
```

Then restart the server to recreate tables.

## Full API Documentation

### Base URL
```
http://localhost:8080
```

### Endpoints Summary

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/reward` | Create new reward |
| POST | `/reward/:rewardId/reverse` | Reverse a reward |
| GET | `/today-stocks/:userId` | Today's stock rewards |
| GET | `/historical-inr/:userId` | Historical INR values |
| GET | `/stats/:userId` | Statistics dashboard |
| GET | `/portfolio/:userId` | Complete portfolio |

---

### 1. Health Check

**Endpoint:** `GET /health`

**Description:** Check if the server is running and database is connected.

**Request:**
```bash
curl http://localhost:8080/health
```

**Response:** `200 OK`
```json
{
  "status": "ok",
  "timestamp": "2025-11-22T10:00:00Z"
}
```

---

### 2. Create Reward

**Endpoint:** `POST /reward`

**Description:** Create a new stock reward for a user. Automatically generates 6 ledger entries (1 debit for shares, 5 credits for cash and fees).

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
  "userId": "12",
  "symbol": "RELIANCE",
  "shares": 1.25,
  "timestamp": "2025-11-22T10:00:00Z"
}
```

**Field Validations:**
- `userId`: Required, string
- `symbol`: Required, string (stock symbol)
- `shares`: Required, number > 0, precision up to 6 decimals
- `timestamp`: Required, RFC3339 format, cannot be in future

**Example Request:**
```bash
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "12",
    "symbol": "RELIANCE",
    "shares": 1.25,
    "timestamp": "2025-11-22T10:00:00Z"
  }'
```

**Response:** `201 Created`
```json
{
  "reward": {
    "id": 1,
    "user_id": "12",
    "symbol": "RELIANCE",
    "shares": 1.25,
    "rewarded_at": "2025-11-22T10:00:00Z",
    "reversed": false,
    "reversed_at": null,
    "created_at": "2025-11-22T10:00:01Z",
    "updated_at": "2025-11-22T10:00:01Z"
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
      "created_at": "2025-11-22T10:00:01Z"
    },
    {
      "id": 2,
      "reward_id": 1,
      "user_id": "12",
      "symbol": "RELIANCE",
      "entry_type": "CREDIT",
      "amount": 3162.5,
      "currency": "INR",
      "ledger_account": "CASH",
      "created_at": "2025-11-22T10:00:01Z"
    },
    {
      "id": 3,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 20.0,
      "currency": "INR",
      "ledger_account": "BROKERAGE_FEE",
      "created_at": "2025-11-22T10:00:01Z"
    },
    {
      "id": 4,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 10.0,
      "currency": "INR",
      "ledger_account": "STT_FEE",
      "created_at": "2025-11-22T10:00:01Z"
    },
    {
      "id": 5,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 5.0,
      "currency": "INR",
      "ledger_account": "GST_FEE",
      "created_at": "2025-11-22T10:00:01Z"
    },
    {
      "id": 6,
      "reward_id": 1,
      "user_id": "12",
      "symbol": null,
      "entry_type": "CREDIT",
      "amount": 2.0,
      "currency": "INR",
      "ledger_account": "EXCHANGE_FEE",
      "created_at": "2025-11-22T10:00:01Z"
    }
  ],
  "totalFees": 37.0
}
```

**Fee Structure:**
- Brokerage: ₹20
- STT (Securities Transaction Tax): ₹10
- GST (Goods & Services Tax): ₹5
- Exchange Fee: ₹2
- **Total Fees: ₹37**

**Error Responses:**

`400 Bad Request` - Invalid input
```json
{
  "error": "Invalid request",
  "message": "shares must be greater than 0"
}
```

`409 Conflict` - Replay attack detected
```json
{
  "error": "Replay Attack",
  "message": "duplicate reward detected: same userId, symbol, and timestamp already exists"
}
```

`500 Internal Server Error` - Server error
```json
{
  "error": "Internal Server Error",
  "message": "Failed to create reward"
}
```

---

### 3. Reverse Reward

**Endpoint:** `POST /reward/:rewardId/reverse`

**Description:** Reverse a reward by creating opposite ledger entries. Original entries are never deleted (audit trail preserved).

**Path Parameters:**
- `rewardId`: Integer, the ID of the reward to reverse

**Example Request:**
```bash
curl -X POST http://localhost:8080/reward/1/reverse
```

**Response:** `200 OK`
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
      "created_at": "2025-11-22T15:30:00Z"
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
      "created_at": "2025-11-22T15:30:00Z"
    }
    // ... 4 more reversal entries
  ],
  "reversedAt": "2025-11-22T15:30:00Z"
}
```

**Error Responses:**

`404 Not Found` - Reward doesn't exist
```json
{
  "error": "Not Found",
  "message": "reward with ID 1 not found"
}
```

`409 Conflict` - Already reversed
```json
{
  "error": "Conflict",
  "message": "reward with ID 1 is already reversed"
}
```

---

### 4. Get Today's Stocks

**Endpoint:** `GET /today-stocks/:userId`

**Description:** Get all stock rewards received by a user today (based on `rewarded_at` date).

**Path Parameters:**
- `userId`: String, the user ID

**Example Request:**
```bash
curl http://localhost:8080/today-stocks/12
```

**Response:** `200 OK`
```json
[
  {
    "id": 1,
    "symbol": "RELIANCE",
    "shares": 1.25,
    "rewardedAt": "2025-11-22T10:00:00Z"
  },
  {
    "id": 2,
    "symbol": "TCS",
    "shares": 2.5,
    "rewardedAt": "2025-11-22T14:30:00Z"
  }
]
```

**Empty Response:** `200 OK`
```json
[]
```

---

### 5. Get Historical INR

**Endpoint:** `GET /historical-inr/:userId`

**Description:** Get historical INR values of all holdings grouped by date. Applies stock split adjustments automatically.

**Path Parameters:**
- `userId`: String, the user ID

**Example Request:**
```bash
curl http://localhost:8080/historical-inr/12
```

**Response:** `200 OK`
```json
[
  {
    "date": "2025-11-20",
    "inrValue": 5125.75
  },
  {
    "date": "2025-11-21",
    "inrValue": 7850.25
  },
  {
    "date": "2025-11-22",
    "inrValue": 12345.5
  }
]
```

**Notes:**
- Values are grouped by reward date
- Stock split factors are applied automatically
- Prices are fetched from price service (cached)

---

### 6. Get Stats

**Endpoint:** `GET /stats/:userId`

**Description:** Get statistics dashboard with today's rewards summary and current portfolio value.

**Path Parameters:**
- `userId`: String, the user ID

**Example Request:**
```bash
curl http://localhost:8080/stats/12
```

**Response:** `200 OK`
```json
{
  "todayRewardsCount": 2,
  "todayTotalShares": 3.75,
  "portfolioValueINR": 12345.5
}
```

**Field Descriptions:**
- `todayRewardsCount`: Number of rewards received today
- `todayTotalShares`: Total shares received today (all symbols combined)
- `portfolioValueINR`: Current value of entire portfolio at current prices

---

### 7. Get Portfolio

**Endpoint:** `GET /portfolio/:userId`

**Description:** Get complete portfolio with current prices and INR values. Applies stock split adjustments automatically.

**Path Parameters:**
- `userId`: String, the user ID

**Example Request:**
```bash
curl http://localhost:8080/portfolio/12
```

**Response:** `200 OK`
```json
[
  {
    "symbol": "RELIANCE",
    "shares": 2.5,
    "currentPrice": 2530.5,
    "inrValue": 6326.25
  },
  {
    "symbol": "TCS",
    "shares": 5.0,
    "currentPrice": 1850.75,
    "inrValue": 9253.75
  }
]
```

**Notes:**
- Sorted alphabetically by symbol
- Stock split adjustments applied automatically
- Prices fetched from price service cache
- Shares precision: 6 decimals
- INR values precision: 4 decimals

---

### Common Error Responses

All endpoints may return:

**500 Internal Server Error**
```json
{
  "error": "Internal Server Error",
  "message": "Failed to fetch data"
}
```

### HTTP Status Codes

| Code | Meaning |
|------|---------|
| 200 | Success |
| 201 | Created (reward created) |
| 400 | Bad Request (validation failed) |
| 404 | Not Found (resource doesn't exist) |
| 409 | Conflict (duplicate/already reversed) |
| 500 | Internal Server Error |

---

## Cron Job Explanation

### Hourly Price Refresh

The system includes an automated cron job that refreshes all cached stock prices every hour.

**Schedule:** `0 * * * *` (Every hour at minute 0)

**Examples:**
- 10:00 AM
- 11:00 AM
- 12:00 PM
- ... and so on

### Implementation Details

**File:** `internal/services/cron_service.go`

**Key Components:**

1. **CronService**: Manages scheduled tasks
   ```go
   type CronService struct {
       cron         *cron.Cron
       priceService *PriceService
   }
   ```

2. **Start()**: Initializes and starts the scheduler
   - Schedules hourly price refresh
   - Logs job registration
   - Runs in background

3. **refreshPrices()**: Hourly job execution
   - Calls `priceService.RefreshAllPrices()`
   - Logs start time, duration, symbols refreshed
   - Handles errors gracefully

4. **Stop()**: Graceful shutdown
   - Called during server shutdown
   - Waits for running jobs to complete

### Lifecycle

```
Server Start
    ↓
CronService.Start()
    ↓
Schedule: "0 * * * *"
    ↓
[Every Hour]
    ↓
refreshPrices()
    ↓
PriceService.RefreshAllPrices()
    ↓
Log: "Refreshed N symbols"
    ↓
[Wait for next hour]
    ↓
Server Shutdown
    ↓
CronService.Stop()
```

### Logs

**Startup:**
```
INFO[2025-11-22 10:00:00] Starting cron service...
INFO[2025-11-22 10:00:00] Scheduled hourly price refresh job
INFO[2025-11-22 10:00:00] Cron service started successfully
```

**Hourly Execution:**
```
INFO[2025-11-22 11:00:00] Starting hourly price refresh              time="2025-11-22T11:00:00Z"
INFO[2025-11-22 11:00:01] Refreshed prices                          symbolsRefreshed=5
INFO[2025-11-22 11:00:01] Hourly price refresh completed            completedAt="2025-11-22T11:00:01Z" duration=1.234s symbolsRefreshed=5
```

**Shutdown:**
```
INFO[2025-11-22 18:00:00] Stopping cron service...
INFO[2025-11-22 18:00:00] Cron service stopped
```

### Manual Trigger (Testing)

You can force a price refresh programmatically:

```go
cronService := services.NewCronService()
count := cronService.ForceRefresh()
fmt.Printf("Refreshed %d symbols\n", count)
```

### Benefits

- **Fresh Prices**: Ensures portfolio values are up-to-date
- **Cache Warming**: Prepopulates cache before user requests
- **Resilience**: If market API fails during request, cached price is used
- **Performance**: Reduces API calls during peak user activity

---

## Edge Case Handling

### 1. Replay Attack Prevention

**Problem:** Same reward submitted multiple times (accidental or malicious)

**Solution:** Database unique constraint
```sql
UNIQUE(user_id, symbol, rewarded_at)
```

**Behavior:**
- First request: ✅ Created (201)
- Duplicate request: ❌ Rejected (409 Conflict)

**Example:**
```json
{
  "error": "Replay Attack",
  "message": "duplicate reward detected: same userId, symbol, and timestamp already exists"
}
```

### 2. Future Timestamp

**Problem:** Client sends timestamp in the future

**Solution:** Validation in `RewardService.validateRequest()`

**Behavior:**
```go
if req.Timestamp.After(time.Now()) {
    return errors.New("timestamp cannot be in the future")
}
```

**Response:** `400 Bad Request`

### 3. Price Service API Failure

**Problem:** External price API is down or slow

**Solution:** Thread-safe cache with fallback logic

**Implementation:**
```go
func (ps *PriceService) GetRandomPrice(symbol string) float64 {
    // Try to fetch from market
    if price, success := ps.fetchPriceFromMarket(symbol); success {
        ps.cache.Lock()
        ps.cache.prices[symbol] = price
        ps.cache.Unlock()
        return price
    }
    
    // Fallback to cached price
    if cachedPrice, ok := ps.GetCachedPrice(symbol); ok {
        log.Warn("Market API failed, using cached price")
        return cachedPrice
    }
    
    // Last resort: random price
    return 1000 + rand.Float64()*2000
}
```

**Success Rate:** 95% (simulated)

**Behavior:**
- API Success: Use fresh price, update cache
- API Failure: Use cached price (if available)
- No Cache: Generate random price (1000-3000 range)

### 4. Stock Split Adjustments

**Problem:** Stock splits change share counts historically

**Solution:** `stock_adjustments` table with automatic application

**Logic:**
```go
// Apply all adjustments that occurred AFTER the reward date
for _, adj := range adjustments {
    if adj.Symbol == symbol && adj.EffectiveDate.After(rewardDate) {
        adjustedShares *= adj.Factor
    }
}
```

**Example:**
```
Reward: 1 share on 2025-01-10
Split:  2-for-1 on 2025-01-15

Portfolio Query (2025-01-20):
  adjustedShares = 1 * 2.0 = 2 shares
```

### 5. Reward Reversal (Already Reversed)

**Problem:** Attempting to reverse an already-reversed reward

**Solution:** Check `reversed` flag before processing

**Behavior:**
```go
if reward.Reversed {
    return fmt.Errorf("reward with ID %d is already reversed", rewardID)
}
```

**Response:** `409 Conflict`

### 6. Database Transaction Failure

**Problem:** Partial writes if server crashes mid-transaction

**Solution:** GORM transaction with rollback

**Implementation:**
```go
tx := db.DB.Begin()
defer func() {
    if r := recover(); r != nil {
        tx.Rollback()
    }
}()

// ... create reward and ledger entries

if err := tx.Commit().Error; err != nil {
    return err
}
```

**Guarantee:** Either all 7 records created (1 reward + 6 ledger) or none

### 7. Concurrent Price Cache Access

**Problem:** Multiple goroutines accessing price cache simultaneously

**Solution:** `sync.RWMutex` for thread-safe operations

**Implementation:**
```go
type PriceCache struct {
    prices    map[string]float64
    mutex     sync.RWMutex
    lastFetch map[string]time.Time
}

// Read: Multiple concurrent readers allowed
func (ps *PriceService) GetCachedPrice(symbol string) (float64, bool) {
    ps.cache.mutex.RLock()
    defer ps.cache.mutex.RUnlock()
    price, ok := ps.cache.prices[symbol]
    return price, ok
}

// Write: Exclusive lock
func (ps *PriceService) GetRandomPrice(symbol string) float64 {
    ps.cache.mutex.Lock()
    defer ps.cache.mutex.Unlock()
    // ... update cache
}
```

### 8. Missing User Portfolio

**Problem:** User has no rewards yet

**Solution:** Return empty array (not error)

**Response:**
```json
[]
```

**HTTP Status:** `200 OK`

### 9. Database Connection Lost

**Problem:** PostgreSQL server goes down

**Solution:** Connection pooling with automatic retry

**Configuration:**
```go
sqlDB.SetMaxIdleConns(10)
sqlDB.SetMaxOpenConns(100)
sqlDB.SetConnMaxLifetime(time.Hour)
```

**Behavior:**
- GORM automatically retries connections
- If database down: `500 Internal Server Error`
- Logs error with full context

### 10. Invalid Ledger Account Enum

**Problem:** Code tries to use invalid enum value

**Solution:** Database CHECK constraint

**Constraint:**
```sql
CHECK (ledger_account IN ('STOCK_ASSET', 'CASH', 'BROKERAGE_FEE', 'STT_FEE', 'GST_FEE', 'EXCHANGE_FEE'))
```

**Behavior:** PostgreSQL rejects insert, GORM returns error

### 11. Precision Loss in Calculations

**Problem:** Floating-point rounding errors

**Solution:** 
1. Use `NUMERIC` types in PostgreSQL
2. Round values explicitly

**Implementation:**
```go
func roundTo(value float64, decimals int) float64 {
    multiplier := 1.0
    for i := 0; i < decimals; i++ {
        multiplier *= 10
    }
    return float64(int(value*multiplier+0.5)) / multiplier
}

// Usage
shares := roundTo(1.234567, 6)  // 1.234567
inrValue := roundTo(3162.4567, 4)  // 3162.4567
```

**Precision Rules:**
- Shares: 6 decimals (NUMERIC(18,6))
- INR: 4 decimals (NUMERIC(18,4))

### 12. Graceful Shutdown During Request

**Problem:** Server shutdown while processing request

**Solution:** Graceful shutdown with timeout

**Implementation:**
```go
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

if err := server.Shutdown(ctx); err != nil {
    log.Fatalf("Server forced to shutdown: %v", err)
}
```

**Behavior:**
- Waits up to 10 seconds for active requests
- New requests rejected immediately
- Forces shutdown after timeout

---

## Postman Collection

Import the Postman collection from `postman/Stocky.postman_collection.json` to test all API endpoints.

**Included Requests:**
1. Health Check
2. Create Reward
3. Reverse Reward
4. Get Today's Stocks
5. Get Historical INR
6. Get Stats
7. Get Portfolio

**Collection Variables:**
- `base_url`: http://localhost:8080
- `userId`: 12

**How to Import:**
1. Open Postman
2. Click "Import" button
3. Select `postman/Stocky.postman_collection.json`
4. Collection appears in sidebar
5. Update variables if needed

## Development

### Adding New Routes

1. Create handler functions in `internal/handlers/`
2. Define routes in `internal/routes/routes.go`
3. Add business logic in `internal/services/`

### Working with Models

The project includes two main models with complete ENUM support:

#### Creating a Reward
```go
import (
    "stocky/internal/models"
    "stocky/internal/db"
    "time"
)

reward := &models.Reward{
    UserID:     "user123",
    Symbol:     "AAPL",
    Shares:     10.500000, // NUMERIC(18,6)
    RewardedAt: time.Now(),
}
db.DB.Create(reward)
```

#### Creating a Ledger Entry
```go
symbol := "AAPL"
entry := &models.LedgerEntry{
    RewardID:      &reward.ID,
    UserID:        "user123",
    Symbol:        &symbol,
    EntryType:     models.EntryTypeDebit,
    Amount:        1500.5000, // NUMERIC(18,4)
    Currency:      models.CurrencyINR,
    LedgerAccount: models.LedgerAccountCash,
}
db.DB.Create(entry)
```

#### Querying with Relationships
```go
var reward models.Reward
db.DB.Preload("LedgerEntries").First(&reward, 1)
```

### Database Migrations

Migrations run automatically on startup. To add new models:
1. Define the model in `internal/models/`
2. Add it to `internal/db/migrations.go` in the `Migrate()` function
3. Restart the server

### Testing Models

Run model tests:
```bash
go test ./internal/models/... -v
```

## Logging

The application uses Logrus for structured logging. Logs include:
- Application startup/shutdown
- HTTP requests (method, path, status, duration, client IP)
- Database connection status
- Errors and warnings

## Graceful Shutdown

The server supports graceful shutdown on receiving SIGINT or SIGTERM signals, ensuring:
- Active connections are all completed
- Database connections are properly closed
- Resources are cleaned up

## Environment Variables

| Variable      | Description          | Default      |
|---------------|----------------------|--------------|
| PORT          | Server port          | 8080         |
| DB_HOST       | Database host        | localhost    |
| DB_PORT       | Database port        | 5432         |
| DB_USER       | Database user        | postgres     |
| DB_PASSWORD   | Database password    | postgres     |
| DB_NAME       | Database name        | assignment   |

## License

This project is licensed under the MIT License.
