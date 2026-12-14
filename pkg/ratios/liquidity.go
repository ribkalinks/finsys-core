package ratios

import (
	"errors"

	"github.com/shopspring/decimal"
)

var ErrZeroDenominator = errors.New("denominator cannot be zero")

type LiquidityMetrics struct {
	CurrentRatio decimal.Decimal
	QuickRatio   decimal.Decimal
	CashRatio    decimal.Decimal
}

func CalculateLiquidity(
	currentAssets decimal.Decimal,
	inventory decimal.Decimal,
	prepaidExpenses decimal.Decimal,
	cashAndEquivalents decimal.Decimal,
	currentLiabilities decimal.Decimal,
) (LiquidityMetrics, error) {
	if currentLiabilities.IsZero() {
		return LiquidityMetrics{}, ErrZeroDenominator
	}

	quickNumerator := currentAssets.Sub(inventory).Sub(prepaidExpenses)

	return LiquidityMetrics{
		CurrentRatio: currentAssets.Div(currentLiabilities),
		QuickRatio:   quickNumerator.Div(currentLiabilities),
		CashRatio:    cashAndEquivalents.Div(currentLiabilities),
	}, nil
}