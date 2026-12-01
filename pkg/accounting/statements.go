package accounting

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// IncomeStatement merepresentasikan laporan laba rugi untuk periode tertentu.
type IncomeStatement struct {
	StartDate         time.Time
	EndDate           time.Time
	TotalRevenue      decimal.Decimal
	DirectExpenses    decimal.Decimal
	GrossProfit       decimal.Decimal
	OperatingExpenses decimal.Decimal
	NetIncome         decimal.Decimal
}

// BalanceSheet merepresentasikan posisi keuangan pada tanggal tertentu.
type BalanceSheet struct {
	AsOf             time.Time
	TotalAssets      decimal.Decimal
	TotalLiabilities decimal.Decimal
	TotalEquity      decimal.Decimal
}

// IsBalanced memeriksa apakah persamaan dasar akuntansi (Assets = Liabilities + Equity) terpenuhi.
func (bs *BalanceSheet) IsBalanced() bool {
	return bs.TotalAssets.Equal(bs.TotalLiabilities.Add(bs.TotalEquity))
}

// GenerateIncomeStatement menyusun laporan laba rugi dari saldo akun pada Ledger.
func GenerateIncomeStatement(ledger *Ledger, startDate, endDate time.Time) (*IncomeStatement, error) {
	if ledger == nil {
		return nil, fmt.Errorf("ledger tidak boleh nil")
	}

	totalRevenue := decimal.Zero
	directExpenses := decimal.Zero
	operatingExpenses := decimal.Zero

	for _, acc := range ledger.GetAllAccounts() {
		bal, err := ledger.GetAccountBalance(acc.ID)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil saldo akun %s: %w", acc.ID, err)
		}

		switch acc.Type {
		case Revenue:
			// NormalBalance Revenue adalah CreditBalance; bal positif berarti pendapatan bersih.
			totalRevenue = totalRevenue.Add(bal)
		case Expense:
			// Pisahkan beban langsung (mis. kode akun diawali "51" atau "COGS") dari beban operasional.
			if acc.Category == "direct" || acc.Category == "cogs" {
				directExpenses = directExpenses.Add(bal)
			} else {
				operatingExpenses = operatingExpenses.Add(bal)
			}
		}
	}

	grossProfit := totalRevenue.Sub(directExpenses)
	netIncome := grossProfit.Sub(operatingExpenses)

	return &IncomeStatement{
		StartDate:         startDate,
		EndDate:           endDate,
		TotalRevenue:      totalRevenue,
		DirectExpenses:    directExpenses,
		GrossProfit:       grossProfit,
		OperatingExpenses: operatingExpenses,
		NetIncome:         netIncome,
	}, nil
}

// GenerateBalanceSheet menyusun neraca dengan memasukkan NetIncome periode berjalan ke ekuitas.
func GenerateBalanceSheet(ledger *Ledger, asOf time.Time, netIncome decimal.Decimal) (*BalanceSheet, error) {
	if ledger == nil {
		return nil, fmt.Errorf("ledger tidak boleh nil")
	}

	totalAssets := decimal.Zero
	totalLiabilities := decimal.Zero
	totalEquity := decimal.Zero

	for _, acc := range ledger.GetAllAccounts() {
		bal, err := ledger.GetAccountBalance(acc.ID)
		if err != nil {
			return nil, fmt.Errorf("gagal mengambil saldo akun %s: %w", acc.ID, err)
		}

		switch acc.Type {
		case Asset:
			// Jika akun contra-asset (mis. Accumulated Depreciation) memiliki NormalBalance CreditBalance,
			// bal positif berarti saldo kredit (mengurangi aset), sehingga dikurangkan dari TotalAssets.
			if acc.NormalBalance == DebitBalance {
				totalAssets = totalAssets.Add(bal)
			} else {
				totalAssets = totalAssets.Sub(bal)
			}
		case Liability:
			if acc.NormalBalance == CreditBalance {
				totalLiabilities = totalLiabilities.Add(bal)
			} else {
				totalLiabilities = totalLiabilities.Sub(bal)
			}
		case Equity:
			// Prive / Drawings dengan NormalBalance DebitBalance akan mengurangi ekuitas.
			if acc.NormalBalance == CreditBalance {
				totalEquity = totalEquity.Add(bal)
			} else {
				totalEquity = totalEquity.Sub(bal)
			}
		}
	}

	totalEquity = totalEquity.Add(netIncome)

	return &BalanceSheet{
		AsOf:             asOf,
		TotalAssets:      totalAssets,
		TotalLiabilities: totalLiabilities,
		TotalEquity:      totalEquity,
	}, nil
}
