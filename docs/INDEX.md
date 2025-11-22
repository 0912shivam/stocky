# Stocky Documentation Index

Welcome to Stocky - Stock Reward Management System

## Quick Links

### 📖 Essential Reading
1. **[README.md](../README.md)** - Complete project documentation (START HERE)
2. **[PROJECT_SUMMARY.md](../PROJECT_SUMMARY.md)** - Project completion summary

### 🚀 Getting Started
3. **[QUICK_START.md](QUICK_START.md)** - Quick setup guide
4. **[IMPLEMENTATION_SUMMARY.md](IMPLEMENTATION_SUMMARY.md)** - Implementation overview

### 📚 API Documentation
5. **[API_REWARD_ENDPOINT.md](API_REWARD_ENDPOINT.md)** - POST /reward endpoint
6. **[GET_ENDPOINTS_API.md](GET_ENDPOINTS_API.md)** - All GET endpoints
7. **[Postman Collection](../postman/Stocky.postman_collection.json)** - API testing collection

### 🗄️ Database
8. **[MODELS_REFERENCE.md](MODELS_REFERENCE.md)** - Database schema and models

### 🔧 Advanced Features
9. **[ADVANCED_FEATURES.md](ADVANCED_FEATURES.md)** - Price caching, cron jobs, reversals
10. **[STOCK_ADJUSTMENTS_HOWTO.md](STOCK_ADJUSTMENTS_HOWTO.md)** - Stock splits guide

### 📝 Additional Resources
11. **[REWARD_ENDPOINT_SUMMARY.md](REWARD_ENDPOINT_SUMMARY.md)** - Reward endpoint summary

---

## Document Descriptions

### README.md (Main Documentation)
**Purpose:** Complete project documentation  
**Sections:**
- Overview & Features
- Tech Stack & Architecture
- Folder Structure
- Database Schema (with ASCII diagram)
- How to Run
- Migration Guide
- Full API Documentation
- Cron Job Explanation
- Edge Case Handling
- Development Guide

**When to read:** Always start here

---

### PROJECT_SUMMARY.md
**Purpose:** Project completion report  
**Content:**
- What was built
- Technology stack
- API endpoints summary
- Code structure
- Testing coverage
- Key features explained
- Edge cases handled
- Production readiness checklist

**When to read:** After setup, for project overview

---

### QUICK_START.md
**Purpose:** Rapid setup guide  
**Content:**
- Installation steps
- Database setup
- Environment configuration
- First API call

**When to read:** When setting up for first time

---

### API_REWARD_ENDPOINT.md
**Purpose:** Detailed POST /reward documentation  
**Content:**
- Endpoint specification
- Request format
- Response format
- Ledger entry breakdown
- Error handling
- Examples

**When to read:** Before implementing reward creation

---

### GET_ENDPOINTS_API.md
**Purpose:** All GET endpoints documentation  
**Content:**
- GET /today-stocks/:userId
- GET /historical-inr/:userId
- GET /stats/:userId
- GET /portfolio/:userId
- Request/response examples
- Query parameters

**When to read:** When implementing query features

---

### MODELS_REFERENCE.md
**Purpose:** Database schema reference  
**Content:**
- Table structures
- Column types
- Relationships
- ENUM values
- Indexes
- Constraints

**When to read:** When working with database

---

### ADVANCED_FEATURES.md
**Purpose:** Advanced functionality guide  
**Content:**
- Price Service with Memory Cache
- Hourly Cron Job
- Stock Adjustments
- Reward Reversals
- Implementation details
- Usage examples

**When to read:** After basic setup, for production features

---

### STOCK_ADJUSTMENTS_HOWTO.md
**Purpose:** Stock split/dividend guide  
**Content:**
- SQL insert examples
- Common split factors
- Testing adjustments
- Multiple adjustments
- Querying adjustments

**When to read:** When handling corporate actions

---

### IMPLEMENTATION_SUMMARY.md
**Purpose:** Implementation details  
**Content:**
- Feature breakdown
- Code organization
- Dependencies
- Build instructions

**When to read:** For development overview

---

### REWARD_ENDPOINT_SUMMARY.md
**Purpose:** Reward endpoint quick reference  
**Content:**
- Quick endpoint overview
- Fee structure
- Ledger breakdown

**When to read:** Quick reference for reward creation

---

## Documentation by Role

### For Developers
1. Start with **README.md** (full overview)
2. Read **IMPLEMENTATION_SUMMARY.md** (code structure)
3. Review **MODELS_REFERENCE.md** (database)
4. Check **API_REWARD_ENDPOINT.md** and **GET_ENDPOINTS_API.md** (API)
5. Study **ADVANCED_FEATURES.md** (advanced topics)

### For DevOps/Deployment
1. Read **README.md** sections:
   - How to Run
   - Migration Guide
   - Environment Variables
2. Review **PROJECT_SUMMARY.md** (production readiness)
3. Check **QUICK_START.md** (setup steps)

### For API Consumers
1. Import **Postman Collection** (API testing)
2. Read **API_REWARD_ENDPOINT.md** (POST /reward)
3. Read **GET_ENDPOINTS_API.md** (query endpoints)
4. Check **README.md** API section (error codes)

### For Database Administrators
1. Read **MODELS_REFERENCE.md** (schema)
2. Check **README.md** Database Schema section
3. Review **STOCK_ADJUSTMENTS_HOWTO.md** (corporate actions)
4. Study **README.md** Migration Guide

### For QA/Testing
1. Import **Postman Collection** (test cases)
2. Read **README.md** Edge Case Handling section
3. Review **API_REWARD_ENDPOINT.md** (error scenarios)
4. Check **PROJECT_SUMMARY.md** (testing coverage)

---

## Quick Reference Tables

### API Endpoints
| Endpoint | Method | Purpose | Doc |
|----------|--------|---------|-----|
| `/health` | GET | Health check | README.md |
| `/reward` | POST | Create reward | API_REWARD_ENDPOINT.md |
| `/reward/:id/reverse` | POST | Reverse reward | ADVANCED_FEATURES.md |
| `/today-stocks/:userId` | GET | Today's rewards | GET_ENDPOINTS_API.md |
| `/historical-inr/:userId` | GET | Historical values | GET_ENDPOINTS_API.md |
| `/stats/:userId` | GET | Statistics | GET_ENDPOINTS_API.md |
| `/portfolio/:userId` | GET | Portfolio | GET_ENDPOINTS_API.md |

### Database Tables
| Table | Purpose | Doc |
|-------|---------|-----|
| rewards | Stock rewards | MODELS_REFERENCE.md |
| ledger_entries | Double-entry ledger | MODELS_REFERENCE.md |
| stock_adjustments | Splits/dividends | STOCK_ADJUSTMENTS_HOWTO.md |

### Key Features
| Feature | Description | Doc |
|---------|-------------|-----|
| Price Caching | Thread-safe cache | ADVANCED_FEATURES.md |
| Cron Jobs | Hourly refresh | ADVANCED_FEATURES.md |
| Stock Splits | Automatic adjustment | STOCK_ADJUSTMENTS_HOWTO.md |
| Reversals | Undo rewards | ADVANCED_FEATURES.md |

---

## File Locations

```
Stocky/
├── README.md                    # Main documentation
├── PROJECT_SUMMARY.md           # Completion summary
│
├── docs/
│   ├── INDEX.md                 # This file
│   ├── QUICK_START.md
│   ├── API_REWARD_ENDPOINT.md
│   ├── GET_ENDPOINTS_API.md
│   ├── MODELS_REFERENCE.md
│   ├── ADVANCED_FEATURES.md
│   ├── STOCK_ADJUSTMENTS_HOWTO.md
│   ├── IMPLEMENTATION_SUMMARY.md
│   └── REWARD_ENDPOINT_SUMMARY.md
│
├── postman/
│   └── Stocky.postman_collection.json
│
└── [source code directories...]
```

---

## Documentation Standards

All documentation follows:
- ✅ Clear section headers
- ✅ Code examples with syntax highlighting
- ✅ Request/response examples
- ✅ ASCII diagrams where applicable
- ✅ Tables for structured data
- ✅ Error handling coverage
- ✅ Quick reference sections

---

## Getting Help

1. **General Questions:** Start with README.md
2. **API Usage:** Check API_REWARD_ENDPOINT.md or GET_ENDPOINTS_API.md
3. **Database:** Review MODELS_REFERENCE.md
4. **Setup Issues:** Follow QUICK_START.md
5. **Advanced Features:** Read ADVANCED_FEATURES.md
6. **Stock Splits:** Consult STOCK_ADJUSTMENTS_HOWTO.md

---

## Contributing to Documentation

When adding new documentation:
1. Place in `docs/` folder
2. Update this INDEX.md
3. Add link in README.md if major doc
4. Follow existing format standards
5. Include code examples
6. Add error scenarios

---

## Documentation Maintenance

**Last Updated:** November 22, 2025  
**Version:** 1.0.0  
**Status:** Complete ✅

For updates or corrections, please update:
1. The relevant documentation file
2. This INDEX.md (if structure changes)
3. README.md (if major changes)

---

**Happy Coding! 🚀**
