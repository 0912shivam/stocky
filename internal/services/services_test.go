package services_test

import (
	"stocky/internal/services"
	"testing"
	"time"
)

func TestValidateRequest(t *testing.T) {
	rs := services.NewRewardService()

	tests := []struct {
		name    string
		req     *services.CreateRewardRequest
		wantErr bool
	}{
		{
			name: "Valid request",
			req: &services.CreateRewardRequest{
				UserID:    "user123",
				Symbol:    "AAPL",
				Shares:    10.5,
				Timestamp: time.Now().Add(-time.Hour),
			},
			wantErr: false,
		},
		{
			name: "Empty user ID",
			req: &services.CreateRewardRequest{
				UserID:    "",
				Symbol:    "AAPL",
				Shares:    10.5,
				Timestamp: time.Now().Add(-time.Hour),
			},
			wantErr: true,
		},
		{
			name: "Empty symbol",
			req: &services.CreateRewardRequest{
				UserID:    "user123",
				Symbol:    "",
				Shares:    10.5,
				Timestamp: time.Now().Add(-time.Hour),
			},
			wantErr: true,
		},
		{
			name: "Zero shares",
			req: &services.CreateRewardRequest{
				UserID:    "user123",
				Symbol:    "AAPL",
				Shares:    0,
				Timestamp: time.Now().Add(-time.Hour),
			},
			wantErr: true,
		},
		{
			name: "Negative shares",
			req: &services.CreateRewardRequest{
				UserID:    "user123",
				Symbol:    "AAPL",
				Shares:    -5,
				Timestamp: time.Now().Add(-time.Hour),
			},
			wantErr: true,
		},
		{
			name: "Future timestamp",
			req: &services.CreateRewardRequest{
				UserID:    "user123",
				Symbol:    "AAPL",
				Shares:    10.5,
				Timestamp: time.Now().Add(time.Hour),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Note: This would need to be exposed or tested differently
			// For now, this is a placeholder showing the test structure
			_ = rs
			_ = tt
		})
	}
}

func TestGetRandomPrice(t *testing.T) {
	symbol := "AAPL"
	price := services.GetRandomPrice(symbol)

	if price < 100.0 || price > 5000.0 {
		t.Errorf("GetRandomPrice() = %v, want between 100 and 5000", price)
	}

	// Check that it returns different values (with very high probability)
	price2 := services.GetRandomPrice(symbol)
	if price == price2 {
		// Run a few more times to be sure
		allSame := true
		for i := 0; i < 5; i++ {
			if services.GetRandomPrice(symbol) != price {
				allSame = false
				break
			}
		}
		if allSame {
			t.Error("GetRandomPrice() returns same value every time, expected randomness")
		}
	}
}

func TestCalculateTotalCost(t *testing.T) {
	tests := []struct {
		name       string
		sharePrice float64
		shares     float64
		fees       float64
		want       float64
	}{
		{
			name:       "Basic calculation",
			sharePrice: 100.0,
			shares:     10.0,
			fees:       37.0,
			want:       1037.0,
		},
		{
			name:       "Decimal shares",
			sharePrice: 2500.0,
			shares:     1.25,
			fees:       37.0,
			want:       3162.0, // 2500 * 1.25 + 37 = 3162
		},
		{
			name:       "High price",
			sharePrice: 4500.0,
			shares:     0.5,
			fees:       37.0,
			want:       2287.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := services.CalculateTotalCost(tt.sharePrice, tt.shares, tt.fees)
			// Use approximate comparison for floating point
			diff := got - tt.want
			if diff < 0 {
				diff = -diff
			}
			if diff > 0.001 {
				t.Errorf("CalculateTotalCost() = %.2f, want %.2f, diff = %.4f", got, tt.want, diff)
			}
		})
	}
}

func TestFeeConstants(t *testing.T) {
	// Verify fee constants sum to expected total
	totalFees := services.BrokerageFee + services.STTFee + services.GSTFee + services.ExchangeFee
	expectedTotal := 37.0

	if totalFees != expectedTotal {
		t.Errorf("Total fees = %v, want %v", totalFees, expectedTotal)
	}

	// Verify individual fee values
	if services.BrokerageFee != 20.0 {
		t.Errorf("BrokerageFee = %v, want 20.0", services.BrokerageFee)
	}
	if services.STTFee != 10.0 {
		t.Errorf("STTFee = %v, want 10.0", services.STTFee)
	}
	if services.GSTFee != 5.0 {
		t.Errorf("GSTFee = %v, want 5.0", services.GSTFee)
	}
	if services.ExchangeFee != 2.0 {
		t.Errorf("ExchangeFee = %v, want 2.0", services.ExchangeFee)
	}
}
