package ratios

import (
	"fmt"

	"github.com/shopspring/decimal"
)

// MarginInput holds income statement figures needed for margin ratios.
type MarginInput struct {
	Revenue         decimal.Decimal
	GrossProfit     decimal.Decimal
	OperatingIncome decimal.Decimal // EBIT
	NetIncome       decimal.Decimal
}

// MarginResult holds core profitability margins as ratios (e.g., 0.20 = 20%).
type MarginResult struct {
	GrossMargin     decimal.Decimal
	OperatingMargin decimal.Decimal
	NetMargin       decimal.Decimal
}

// ReturnInput holds balance sheet averages and capital figures for return ratios.
type ReturnInput struct {
	NetIncome       decimal.Decimal
	EBIT            decimal.Decimal
	AvgTotalAssets  decimal.Decimal
	AvgEquity       decimal.Decimal
	CapitalEmployed decimal.Decimal // Total Assets - Current Liabilities (or Equity + Non-Current Debt)
}

// ReturnResult holds core return ratios as decimals (e.g., 0.18 = 18%).
type ReturnResult struct {
	ROA  decimal.Decimal
	ROE  decimal.Decimal
	ROCE decimal.Decimal
}

// CalculateMargins computes gross, operating (EBIT), and net profit margins.
func CalculateMargins(in MarginInput) (MarginResult, error) {
	if in.Revenue.IsZero() {
		return MarginResult{}, fmt.Errorf("calculate margins: revenue: %w", ErrZeroDenominator)
	}

	return MarginResult{
		GrossMargin:     in.GrossProfit.Div(in.Revenue),
		OperatingMargin: in.OperatingIncome.Div(in.Revenue),
		NetMargin:       in.NetIncome.Div(in.Revenue),
	}, nil
}

// CalculateReturns computes ROA, ROE, and ROCE using period-average bases.
func CalculateReturns(in ReturnInput) (ReturnResult, error) {
	if in.AvgTotalAssets.IsZero() {
		return ReturnResult{}, fmt.Errorf("calculate returns: avg total assets: %w", ErrZeroDenominator)
	}
	if in.AvgEquity.IsZero() {
		return ReturnResult{}, fmt.Errorf("calculate returns: avg equity: %w", ErrZeroDenominator)
	}
	if in.CapitalEmployed.IsZero() {
		return ReturnResult{}, fmt.Errorf("calculate returns: capital employed: %w", ErrZeroDenominator)
	}

	return ReturnResult{
		ROA:  in.NetIncome.Div(in.AvgTotalAssets),
		ROE:  in.NetIncome.Div(in.AvgEquity),
		ROCE: in.EBIT.Div(in.CapitalEmployed),
	}, nil
}
