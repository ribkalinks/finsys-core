package ratios

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestCalculateMargins(t *testing.T) {
	tests := []struct {
		name           string
		input          MarginInput
		wantGross      string
		wantOperating  string
		wantNet        string
		wantErr        bool
	}{
		{
			name: "normal case",
			input: MarginInput{
				Revenue:         decimal.RequireFromString("1000.00"),
				GrossProfit:     decimal.RequireFromString("400.00"),
				OperatingIncome: decimal.RequireFromString("180.00"),
				NetIncome:       decimal.RequireFromString("120.00"),
			},
			wantGross:     "0.4000",
			wantOperating: "0.1800",
			wantNet:       "0.1200",
			wantErr:       false,
		},
		{
			name: "zero revenue guard",
			input: MarginInput{
				Revenue:         decimal.Zero,
				GrossProfit:     decimal.RequireFromString("100.00"),
				OperatingIncome: decimal.RequireFromString("50.00"),
				NetIncome:       decimal.RequireFromString("25.00"),
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Sesuaikan nama fungsi jika di profitability.go bukan CalculateMargins.
			got, err := CalculateMargins(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			assertDecimalEqual(t, "GrossMargin", got.GrossMargin, decimal.RequireFromString(tc.wantGross), 4)
			assertDecimalEqual(t, "OperatingMargin", got.OperatingMargin, decimal.RequireFromString(tc.wantOperating), 4)
			assertDecimalEqual(t, "NetMargin", got.NetMargin, decimal.RequireFromString(tc.wantNet), 4)
		})
	}
}

func TestCalculateReturns(t *testing.T) {
	t.Run("negative net income with positive equity", func(t *testing.T) {
		input := ReturnInput{
			NetIncome:       decimal.RequireFromString("-50.00"),
			EBIT:            decimal.RequireFromString("-20.00"),
			AvgTotalAssets:  decimal.RequireFromString("500.00"),
			AvgEquity:       decimal.RequireFromString("200.00"),
			CapitalEmployed: decimal.RequireFromString("350.00"),
		}

		// harus di sesuaikan nama fungsi & field output jika di profitability.go berbeda.
		got, err := CalculateReturns(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !got.ROE.IsNegative() {
			t.Fatalf("expected negative ROE, got %s", got.ROE.String())
		}
	})

	t.Run("zero denominator guard", func(t *testing.T) {
		input := ReturnInput{
			NetIncome:       decimal.RequireFromString("100.00"),
			AvgTotalAssets:  decimal.Zero,
			AvgEquity:       decimal.Zero,
			CapitalEmployed: decimal.Zero,
		}

		_, err := CalculateReturns(input)
		if err == nil {
			t.Fatal("expected error for zero denominator, got nil")
		}
	})
}

