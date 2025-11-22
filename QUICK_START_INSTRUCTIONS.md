# Stocky - Quick Start Instructions

## 🚀 Running the Application

### Step 1: Update Database Password

Edit the `.env` file and set your PostgreSQL password:

```env
DB_PASSWORD=your_actual_postgres_password
```

### Step 2: Start PostgreSQL (if not running)

```powershell
.\make.ps1 start-pg
```

Or manually:
```powershell
net start postgresql-x64-16
```

### Step 3: Run the Application

```powershell
.\make.ps1 run
```

The application will:
- ✅ Load environment variables from `.env`
- ✅ Check PostgreSQL connection
- ✅ Automatically create `assignment` database if it doesn't exist
- ✅ Run all migrations (create tables, enums, indexes)
- ✅ Start the cron job (hourly stock price refresh)
- ✅ Start the HTTP server on `http://localhost:8080`

### Step 4: Verify the Server is Running

Visit: http://localhost:8080/health

Or use curl:
```powershell
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "healthy",
  "database": "connected",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

---

## 📋 Available Commands

All commands are available via the `make.ps1` PowerShell script:

### Run Commands
```powershell
.\make.ps1 run          # Run the application (auto-creates DB)
.\make.ps1 build        # Build the application binary
.\make.ps1 test         # Run all tests
```

### Database Commands
```powershell
.\make.ps1 migrate      # Run database migrations only
.\make.ps1 createdb     # Create the database manually
.\make.ps1 dropdb       # Drop the database (WARNING: deletes data)
```

### Utility Commands
```powershell
.\make.ps1 clean        # Remove build artifacts
.\make.ps1 install      # Install Go dependencies
.\make.ps1 start-pg     # Start PostgreSQL service
.\make.ps1 help         # Show help menu
```

---

## 🔧 Troubleshooting

### PostgreSQL Connection Failed

**Error:** `password authentication failed for user "postgres"`

**Solution:** Update `DB_PASSWORD` in `.env` file with your actual PostgreSQL password.

### Database Already Exists

The application automatically handles this case. If the database exists, it will skip creation and proceed with migrations.

### Port 8080 Already in Use

**Error:** `bind: address already in use`

**Solution:** Change the `PORT` in `.env` file to a different port (e.g., `8081`).

### Go Command Not Found

**Error:** `go: command not found`

**Solution:** The `make.ps1` script uses the full path to Go. Ensure Go is installed at:
```
C:\Program Files\Go\bin\go.exe
```

If installed elsewhere, update the paths in `make.ps1`.

---

## 📚 API Endpoints

Once the server is running, you can test these endpoints:

### 1. Health Check
```bash
GET http://localhost:8080/health
```

### 2. Create Reward
```bash
POST http://localhost:8080/api/rewards/reward
Content-Type: application/json

{
  "userId": 12,
  "points": 100,
  "timestamp": "2024-01-15T10:00:00Z"
}
```

### 3. Reverse Reward
```bash
POST http://localhost:8080/api/rewards/reverse
Content-Type: application/json

{
  "userId": 12,
  "points": 50,
  "timestamp": "2024-01-15T11:00:00Z"
}
```

### 4. Get Today's Stocks
```bash
GET http://localhost:8080/api/rewards/today-stocks?userId=12
```

### 5. Get Historical INR
```bash
GET http://localhost:8080/api/rewards/historical-inr?userId=12
```

### 6. Get Stats
```bash
GET http://localhost:8080/api/rewards/stats?userId=12
```

### 7. Get Portfolio
```bash
GET http://localhost:8080/api/rewards/portfolio?userId=12
```

---

## 🧪 Testing

Run all tests:
```powershell
.\make.ps1 test
```

Expected output:
```
ok      stocky/internal/models          0.5s
ok      stocky/internal/services        1.2s
PASS
```

---

## 📖 Documentation

For complete documentation, see:

- **README.md** - Full project documentation (1,500+ lines)
- **docs/INDEX.md** - Documentation index
- **docs/QUICK_START.md** - Quick start guide
- **docs/API_REWARD_ENDPOINT.md** - Reward API details
- **docs/GET_ENDPOINTS_API.md** - GET endpoints documentation
- **docs/MODELS_REFERENCE.md** - Database models reference
- **docs/ADVANCED_FEATURES.md** - Advanced features guide
- **postman/Stocky.postman_collection.json** - Postman collection for API testing

---

## ✅ Project Features

- ✅ **Automatic Database Setup** - Auto-creates database on first run
- ✅ **Stock Rewards System** - Convert points to stocks at current prices
- ✅ **Hourly Price Refresh** - Cron job updates stock prices automatically
- ✅ **Transaction History** - Complete ledger of all reward operations
- ✅ **Portfolio Tracking** - Real-time stock holdings with current values
- ✅ **Edge Case Handling** - Handles negative points, price changes, reversals
- ✅ **Comprehensive Testing** - 10 unit tests covering all scenarios
- ✅ **Production Ready** - Structured logging, error handling, graceful shutdown

---

## 🎉 Success Checklist

After running `.\make.ps1 run`, verify:

- [ ] PostgreSQL service is running
- [ ] Database `assignment` is created
- [ ] Tables are created: `rewards`, `ledger_entries`, `stock_adjustments`
- [ ] Server is listening on `http://localhost:8080`
- [ ] Health check returns `200 OK`
- [ ] Cron job logs show "Stock price updated successfully"

---

## 📞 Support

If you encounter any issues:

1. Check the logs in the terminal output
2. Verify PostgreSQL is running: `Get-Service postgresql-x64-16`
3. Verify `.env` file has correct credentials
4. Check database exists: `.\make.ps1 createdb`
5. Run tests to verify code: `.\make.ps1 test`

For more help, refer to the full documentation in `README.md`.

---

**Happy coding! 🚀**
