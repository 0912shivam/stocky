# Stock Adjustments Reference

## How to Insert Stock Adjustments

Stock adjustments (splits, reverse splits, etc.) are stored in the `stock_adjustments` table and automatically applied in historical calculations and portfolio calculations.

---

## SQL Insert Examples

### 1. 2-for-1 Stock Split

```sql
INSERT INTO stock_adjustments (symbol, factor, adjustment_type, effective_date)
VALUES ('RELIANCE', 2.0, 'SPLIT', '2025-01-15 00:00:00');
```

**Effect**: All rewards received before 2025-01-15 will have their shares multiplied by 2.0 in calculations after this date.

### 2. 1-for-2 Reverse Split

```sql
INSERT INTO stock_adjustments (symbol, factor, adjustment_type, effective_date)
VALUES ('TCS', 0.5, 'REVERSE_SPLIT', '2025-02-01 00:00:00');
```

**Effect**: All rewards received before 2025-02-01 will have their shares multiplied by 0.5 in calculations after this date.

### 3. 10% Stock Dividend

```sql
INSERT INTO stock_adjustments (symbol, factor, adjustment_type, effective_date)
VALUES ('INFY', 1.1, 'DIVIDEND', '2025-03-01 00:00:00');
```

**Effect**: All rewards received before 2025-03-01 will have their shares multiplied by 1.1 in calculations after this date.

### 4. Merger Adjustment

```sql
INSERT INTO stock_adjustments (symbol, factor, adjustment_type, effective_date)
VALUES ('HDFC', 1.5, 'MERGER', '2025-04-01 00:00:00');
```

**Effect**: All rewards received before 2025-04-01 will have their shares multiplied by 1.5 in calculations after this date.

---

## Common Split Factors

| Split Type | Factor | Description |
|------------|--------|-------------|
| 2-for-1 | 2.0 | Each share becomes 2 shares |
| 3-for-1 | 3.0 | Each share becomes 3 shares |
| 5-for-1 | 5.0 | Each share becomes 5 shares |
| 1-for-2 (Reverse) | 0.5 | 2 shares become 1 share |
| 1-for-5 (Reverse) | 0.2 | 5 shares become 1 share |
| 1-for-10 (Reverse) | 0.1 | 10 shares become 1 share |

---

## Example Scenario

### Setup
1. User receives 1 share of RELIANCE on 2025-01-10
2. RELIANCE announces 2-for-1 split effective 2025-01-15

### Insert Adjustment
```sql
INSERT INTO stock_adjustments (symbol, factor, adjustment_type, effective_date)
VALUES ('RELIANCE', 2.0, 'SPLIT', '2025-01-15 00:00:00');
```

### Impact

**Before Split (2025-01-14)**:
```bash
curl http://localhost:8080/portfolio/12
# Response shows 1 share of RELIANCE
```

**After Split (2025-01-16)**:
```bash
curl http://localhost:8080/portfolio/12
# Response shows 2 shares of RELIANCE (split applied)
```

**Historical INR**:
```bash
curl http://localhost:8080/historical-inr/12
# Date 2025-01-10: 1 share * price
# Date 2025-01-16: 2 shares * price (split applied)
```

---

## Multiple Adjustments

The system supports multiple adjustments for the same symbol:

```sql
-- First split: 2-for-1 on 2025-01-15
INSERT INTO stock_adjustments (symbol, factor, adjustment_type, effective_date)
VALUES ('RELIANCE', 2.0, 'SPLIT', '2025-01-15 00:00:00');

-- Second split: 3-for-1 on 2025-06-15
INSERT INTO stock_adjustments (symbol, factor, adjustment_type, effective_date)
VALUES ('RELIANCE', 3.0, 'SPLIT', '2025-06-15 00:00:00');
```

**Result**: 
- Reward from 2025-01-10: 1 share → 2 shares (after 1st split) → 6 shares (after 2nd split)
- Total factor applied: 2.0 * 3.0 = 6.0

---

## Testing Adjustments

### 1. Create a Reward (Before Split)
```bash
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "12",
    "symbol": "RELIANCE",
    "shares": 1.0,
    "timestamp": "2025-01-10T10:00:00Z"
  }'
```

### 2. Check Portfolio (Before Split)
```bash
curl http://localhost:8080/portfolio/12
# Should show 1 share of RELIANCE
```

### 3. Insert Stock Split
```sql
-- Connect to database
psql -U postgres -d assignment

-- Insert split
INSERT INTO stock_adjustments (symbol, factor, adjustment_type, effective_date)
VALUES ('RELIANCE', 2.0, 'SPLIT', '2025-01-15 00:00:00');
```

### 4. Check Portfolio (After Split)
```bash
curl http://localhost:8080/portfolio/12
# Should show 2 shares of RELIANCE (split applied)
```

### 5. Check Historical INR
```bash
curl http://localhost:8080/historical-inr/12
# Shows INR values with split applied for dates after 2025-01-15
```

---

## Querying Adjustments

### View All Adjustments
```sql
SELECT * FROM stock_adjustments ORDER BY effective_date DESC;
```

### View Adjustments for Specific Symbol
```sql
SELECT * FROM stock_adjustments 
WHERE symbol = 'RELIANCE' 
ORDER BY effective_date DESC;
```

### View Recent Adjustments
```sql
SELECT * FROM stock_adjustments 
WHERE effective_date >= NOW() - INTERVAL '30 days'
ORDER BY effective_date DESC;
```

---

## Important Notes

1. **Effective Date**: The adjustment is applied to all rewards received **before** this date
2. **Multiple Factors**: If multiple adjustments exist, they are applied in chronological order
3. **Precision**: Factor is stored as NUMERIC(18,6) for high precision
4. **Automatic Application**: No manual calculation needed - the system applies adjustments automatically
5. **Historical Accuracy**: Original reward data is never modified, ensuring audit trail integrity

---

## Reverting an Adjustment (Not Recommended)

If you need to remove an adjustment:

```sql
DELETE FROM stock_adjustments WHERE id = 1;
```

**Warning**: This will immediately affect all portfolio and historical calculations. Use with caution.

Better approach: Insert a **reverse adjustment** to cancel the effect:

```sql
-- Original: 2-for-1 split (factor 2.0)
-- To reverse: Insert 1-for-2 reverse split (factor 0.5)
INSERT INTO stock_adjustments (symbol, factor, adjustment_type, effective_date)
VALUES ('RELIANCE', 0.5, 'REVERSE_SPLIT', '2025-01-20 00:00:00');
```

This preserves the audit trail of what happened and when.
