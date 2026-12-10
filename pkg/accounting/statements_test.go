package accounting

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestFinancialStatementsWithAdjustments(t *testing.T) {
	startDate := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	ledger := NewLedger()

	accounts := []*Account{
		{ID: "101", Name: "Cash", Type: Asset, NormalBalance: DebitBalance},
		{ID: "102", Name: "Prepaid Insurance", Type: Asset, NormalBalance: DebitBalance},
		{ID: "103", Name: "Accounts Receivable", Type: Asset, NormalBalance: DebitBalance},
		{ID: "104", Name: "Accumulated Depreciation - Equipment", Type: Asset, NormalBalance: CreditBalance},
		{ID: "105", Name: "Allowance for Doubtful Accounts", Type: Asset, NormalBalance: CreditBalance},
		{ID: "150", Name: "Equipment", Type: Asset, NormalBalance: DebitBalance},
		{ID: "201", Name: "Accrued Wages Payable", Type: Liability, NormalBalance: CreditBalance},
		{ID: "202", Name: "Unearned Service Revenue", Type: Liability, NormalBalance: CreditBalance},
		{ID: "301", Name: "Capital", Type: Equity, NormalBalance: CreditBalance},
		{ID: "401", Name: "Service Revenue", Type: Revenue, NormalBalance: CreditBalance},
		{ID: "501", Name: "Direct Cost of Service", Type: Expense, NormalBalance: DebitBalance, Category: "direct"},
		{ID: "601", Name: "Wages Expense", Type: Expense, NormalBalance: DebitBalance},
		{ID: "602", Name: "Insurance Expense", Type: Expense, NormalBalance: DebitBalance},
		{ID: "603", Name: "Depreciation Expense", Type: Expense, NormalBalance: DebitBalance},
		{ID: "604", Name: "Bad Debt Expense", Type: Expense, NormalBalance: DebitBalance},
	}

	for _, acc := range accounts {
		if err := ledger.AddAccount(acc); err != nil {
			t.Fatalf("gagal menambahkan akun %s: %v", acc.ID, err)
		}
	}

	// Transaksi awal periode
	entries := []*JournalEntry{
		{
			ID:          "JE-INIT-1",
			Date:        startDate,
			Description: "Initial capital, equipment, and prepaid insurance",
			Lines: []JournalLine{
				{AccountID: "101", Type: Debit, Amount: decimal.NewFromInt(20000)},
				{AccountID: "102", Type: Debit, Amount: decimal.NewFromInt(2400)},
				{AccountID: "103", Type: Debit, Amount: decimal.NewFromInt(5000)},
				{AccountID: "150", Type: Debit, Amount: decimal.NewFromInt(12000)},
				{AccountID: "202", Type: Credit, Amount: decimal.NewFromInt(3000)},
				{AccountID: "301", Type: Credit, Amount: decimal.NewFromInt(36400)},
			},
		},
		{
			ID:          "JE-INIT-2",
			Date:        startDate.AddDate(0, 2, 0),
			Description: "Service revenue and direct cost",
			Lines: []JournalLine{
				{AccountID: "101", Type: Debit, Amount: decimal.NewFromInt(15000)},
				{AccountID: "401", Type: Credit, Amount: decimal.NewFromInt(15000)},
				{AccountID: "501", Type: Debit, Amount: decimal.NewFromInt(4000)},
				{AccountID: "101", Type: Credit, Amount: decimal.NewFromInt(4000)},
			},
		},
	}

	for _, je := range entries {
		if err := ledger.PostJournal(je); err != nil {
			t.Fatalf("gagal memposting %s: %v", je.ID, err)
		}
	}

	// Jurnal penyesuaian akhir periode
	adjWages, err := NewAccruedExpenseEntry("ADJ-1", endDate, "Accrued wages at year end", "601", "201", decimal.NewFromInt(1200))
	if err != nil {
		t.Fatalf("ADJ-1 error: %v", err)
	}

	adjInsurance, err := NewPrepaidExpenseAdjustmentEntry("ADJ-2", endDate, "Used insurance for the year", "602", "102", decimal.NewFromInt(1400))
	if err != nil {
		t.Fatalf("ADJ-2 error: %v", err)
	}

	adjAccruedRev, err := NewAccruedRevenueEntry("ADJ-3", endDate, "Unbilled completed work", "103", "401", decimal.NewFromInt(2000))
	if err != nil {
		t.Fatalf("ADJ-3 error: %v", err)
	}

	adjUnearned, err := NewUnearnedRevenueAdjustmentEntry("ADJ-4", endDate, "Earned portion of advance billing", "202", "401", decimal.NewFromInt(1000))
	if err != nil {
		t.Fatalf("ADJ-4 error: %v", err)
	}

	adjDep, err := NewDepreciationEntry("ADJ-5", endDate, "Annual equipment depreciation", "603", "104", decimal.NewFromInt(1800))
	if err != nil {
		t.Fatalf("ADJ-5 error: %v", err)
	}

	adjBadDebt, err := NewAllowanceForDoubtfulAccountsEntry("ADJ-6", endDate, "Estimated uncollectible accounts", "604", "105", decimal.NewFromInt(500))
	if err != nil {
		t.Fatalf("ADJ-6 error: %v", err)
	}

	for _, adj := range []*JournalEntry{adjWages, adjInsurance, adjAccruedRev, adjUnearned, adjDep, adjBadDebt} {
		if err := ledger.PostJournal(adj); err != nil {
			t.Fatalf("gagal memposting penyesuaian %s: %v", adj.ID, err)
		}
	}

	// Verifikasi TrialBalance tetap seimbang setelah penyesuaian
	tb, err := GenerateTrialBalance(ledger, endDate)
	if err != nil {
		t.Fatalf("GenerateTrialBalance error: %v", err)
	}
	if !tb.IsBalanced() {
		t.Fatalf("TrialBalance tidak seimbang: Debit=%s, Credit=%s", tb.TotalDebit.String(), tb.TotalCredit.String())
	}

	// Verifikasi IncomeStatement
	// TotalRevenue = 15000 + 2000 + 1000 = 18000
	// DirectExpenses = 4000 -> GrossProfit = 14000
	// OperatingExpenses = 1200 + 1400 + 1800 + 500 = 4900 -> NetIncome = 9100
	is, err := GenerateIncomeStatement(ledger, startDate, endDate)
	if err != nil {
		t.Fatalf("GenerateIncomeStatement error: %v", err)
	}

	if !is.TotalRevenue.Equal(decimal.NewFromInt(18000)) {
		t.Errorf("TotalRevenue diharapkan 18000, dapat %s", is.TotalRevenue.String())
	}
	if !is.GrossProfit.Equal(decimal.NewFromInt(14000)) {
		t.Errorf("GrossProfit diharapkan 14000, dapat %s", is.GrossProfit.String())
	}
	if !is.NetIncome.Equal(decimal.NewFromInt(9100)) {
		t.Errorf("NetIncome diharapkan 9100, dapat %s", is.NetIncome.String())
	}

	// Verifikasi BalanceSheet
	// Cash = 20000 + 15000 - 4000 = 31000
	// Prepaid Insurance = 2400 - 1400 = 1000
	// Accounts Receivable = 5000 + 2000 = 7000
	// Equipment = 12000
	// Contra-asset: Accumulated Depreciation = 1800, Allowance = 500 -> TotalAssets = 31000 + 1000 + 7000 + 12000 - 1800 - 500 = 48700
	// Liabilities: Accrued Wages (1200) + Unearned Revenue (3000 - 1000 = 2000) = 3200
	// Equity: Capital (36400) + NetIncome (9100) = 45500
	// Liabilities + Equity = 3200 + 45500 = 48700
	bs, err := GenerateBalanceSheet(ledger, endDate, is.NetIncome)
	if err != nil {
		t.Fatalf("GenerateBalanceSheet error: %v", err)
	}
	if !bs.IsBalanced() {
		t.Errorf("BalanceSheet tidak seimbang: Assets=%s, Liabilities=%s, Equity=%s",
			bs.TotalAssets.String(), bs.TotalLiabilities.String(), bs.TotalEquity.String())
	}
	if !bs.TotalAssets.Equal(decimal.NewFromInt(48700)) {
		t.Errorf("TotalAssets diharapkan 48700, dapat %s", bs.TotalAssets.String())
	}
}

func TestAdjustmentValidationErrors(t *testing.T) {
	now := time.Now()
	if _, err := NewAccruedExpenseEntry("", now, "desc", "601", "201", decimal.NewFromInt(100)); err == nil {
		t.Error("diharapkan error untuk ID kosong")
	}
	if _, err := NewAccruedExpenseEntry("ADJ-X", now, "desc", "601", "601", decimal.NewFromInt(100)); err == nil {
		t.Error("diharapkan error ketika akun debit dan kredit sama")
	}
	if _, err := NewDepreciationEntry("ADJ-Y", now, "desc", "603", "104", decimal.Zero); err == nil {
		t.Error("diharapkan error untuk nominal nol")
	}
}