package ratios

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"
)

func assertDecimalEqual(t *testing.T, name string, got, want decimal.Decimal, scale int32) {
	t.Helper()
	gotRounded := got.Round(scale)
	wantRounded := want.Round(scale)
	if !gotRounded.Equal(wantRounded) {
		t.Errorf("%s: got %s, want %s", name, gotRounded.String(), wantRounded.String())
	}
}

func TestCalculateLiquidity(t *testing.T) {
	d := decimal.NewFromFloat

	tests := []struct {
		name               string
		currentAssets      decimal.Decimal
		inventory          decimal.Decimal
		prepaidExpenses    decimal.Decimal
		cashAndEquivalents decimal.Decimal
		currentLiabilities decimal.Decimal
		wantCurrent        decimal.Decimal
		wantQuick          decimal.Decimal
		wantCash           decimal.Decimal
		wantErr            error
	}{
		{
			name:               "normal case",
			currentAssets:      d(50000),
			inventory:          d(12000),
			prepaidExpenses:    d(3000),
			cashAndEquivalents: d(15000),
			currentLiabilities: d(25000),
			wantCurrent:        d(2.00),
			wantQuick:          d(1.40),
			wantCash:           d(0.60),
			wantErr:            nil,
		},
		{
			name:               "zero inventory and prepaid",
			currentAssets:      d(30000),
			inventory:          decimal.Zero,
			prepaidExpenses:    decimal.Zero,
			cashAndEquivalents: d(10000),
			currentLiabilities: d(15000),
			wantCurrent:        d(2.00),
			wantQuick:          d(2.00),
			wantCash:           d(0.6667),
			wantErr:            nil,
		},
		{
			name:               "zero current liabilities returns error",
			currentAssets:      d(50000),
			inventory:          d(10000),
			prepaidExpenses:    d(1000),
			cashAndEquivalents: d(15000),
			currentLiabilities: decimal.Zero,
			wantErr:            ErrZeroDenominator,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CalculateLiquidity(
				tc.currentAssets,
				tc.inventory,
				tc.prepaidExpenses,
				tc.cashAndEquivalents,
				tc.currentLiabilities,
			)

			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tc.wantErr)
				}
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			assertDecimalEqual(t, "CurrentRatio", got.CurrentRatio, tc.wantCurrent, 4)
			assertDecimalEqual(t, "QuickRatio", got.QuickRatio, tc.wantQuick, 4)
			assertDecimalEqual(t, "CashRatio", got.CashRatio, tc.wantCash, 4)
		})
	}
}