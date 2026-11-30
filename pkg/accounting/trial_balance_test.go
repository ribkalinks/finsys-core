package accounting

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestGenerateTrialBalance_BalancedWithNormalAndContraBalances(t *testing.T) {
	asOf := time.Date(2026, time.December, 31, 0, 0, 0, 0, time.UTC)
	ledger := NewLedger()

	accounts := []*Account{
		{ID: "101", Name: "Cash", Type: Asset, NormalBalance: DebitBalance},
		{ID: "201", Name: "Accounts Payable", Type: Liability, NormalBalance: CreditBalance},
		{ID: "301", Name: "Capital", Type: Equity, NormalBalance: CreditBalance},
		{ID: "401", Name: "Service Revenue", Type: Revenue, NormalBalance: CreditBalance},
		{ID: "501", Name: "Rent Expense", Type: Expense, NormalBalance: DebitBalance},
	}

	for _, acc := range accounts {
		if err := ledger.AddAccount(acc); err != nil {
			t.Fatalf("gagal menambahkan akun %s: %v", acc.ID, err)
		}
	}

	// 1. Setoran modal awal & kas: Debit Cash 10000, Credit Capital 10000
	je1 := &JournalEntry{
		ID:          "JE-001",
		Date:        asOf,
		Description: "Initial capital investment",
		Lines: []JournalLine{
			{AccountID: "101", Type: Debit, Amount: decimal.NewFromInt(10000)},
			{AccountID: "301", Type: Credit, Amount: decimal.NewFromInt(10000)},
		},
	}
	if err := ledger.PostJournal(je1); err != nil {
		t.Fatalf("gagal memposting JE-001: %v", err)
	}

	// 2. Pendapatan jasa tunai: Debit Cash 3500, Credit Revenue 3500
	je2 := &JournalEntry{
		ID:          "JE-002",
		Date:        asOf,
		Description: "Cash service revenue",
		Lines: []JournalLine{
			{AccountID: "101", Type: Debit, Amount: decimal.NewFromInt(3500)},
			{AccountID: "401", Type: Credit, Amount: decimal.NewFromInt(3500)},
		},
	}
	if err := ledger.PostJournal(je2); err != nil {
		t.Fatalf("gagal memposting JE-002: %v", err)
	}

	// 3. Pembayaran sewa: Debit Rent Expense 1500, Credit Cash 1500
	je3 := &JournalEntry{
		ID:          "JE-003",
		Date:        asOf,
		Description: "Monthly rent payment",
		Lines: []JournalLine{
			{AccountID: "501", Type: Debit, Amount: decimal.NewFromInt(1500)},
			{AccountID: "101", Type: Credit, Amount: decimal.NewFromInt(1500)},
		},
	}
	if err := ledger.PostJournal(je3); err != nil {
		t.Fatalf("gagal memposting JE-003: %v", err)
	}

	// 4. Pembelian perlengkapan secara kredit: Debit Rent Expense (contoh beban) 500, Credit Accounts Payable 500
	je4 := &JournalEntry{
		ID:          "JE-004",
		Date:        asOf,
		Description: "Accrued/credit payable item",
		Lines: []JournalLine{
			{AccountID: "501", Type: Debit, Amount: decimal.NewFromInt(500)},
			{AccountID: "201", Type: Credit, Amount: decimal.NewFromInt(500)},
		},
	}
	if err := ledger.PostJournal(je4); err != nil {
		t.Fatalf("gagal memposting JE-004: %v", err)
	}

	tb, err := GenerateTrialBalance(ledger, asOf)
	if err != nil {
		t.Fatalf("GenerateTrialBalance mengembalikan error tak terduga: %v", err)
	}

	if !tb.IsBalanced() {
		t.Errorf("neraca saldo seharusnya seimbang: Debit=%s, Credit=%s", tb.TotalDebit.String(), tb.TotalCredit.String())
	}

	// Total Debit = Cash (10000 + 3500 - 1500 = 12000) + Rent Expense (1500 + 500 = 2000) = 14000
	// Total Credit = Accounts Payable (500) + Capital (10000) + Revenue (3500) = 14000
	expectedTotal := decimal.NewFromInt(14000)
	if !tb.TotalDebit.Equal(expectedTotal) {
		t.Errorf("TotalDebit diharapkan %s, dapat %s", expectedTotal.String(), tb.TotalDebit.String())
	}
	if !tb.TotalCredit.Equal(expectedTotal) {
		t.Errorf("TotalCredit diharapkan %s, dapat %s", expectedTotal.String(), tb.TotalCredit.String())
	}

	// Pastikan urutan baris terurut berdasarkan AccountID
	if len(tb.Rows) != 5 {
		t.Fatalf("jumlah baris diharapkan 5, dapat %d", len(tb.Rows))
	}
	if tb.Rows[0].AccountID != "101" || !tb.Rows[0].Debit.Equal(decimal.NewFromInt(12000)) {
		t.Errorf("baris pertama (Cash) tidak sesuai: %+v", tb.Rows[0])
	}
}

func TestGenerateTrialBalance_NilLedger(t *testing.T) {
	_, err := GenerateTrialBalance(nil, time.Now())
	if err == nil {
		t.Fatal("diharapkan mengembalikan error ketika ledger bernilai nil")
	}
}