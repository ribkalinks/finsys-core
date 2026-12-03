package accounting

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// NewAccruedExpenseEntry membuat jurnal penyesuaian untuk beban yang sudah terjadi
// pada periode berjalan namun belum dibayar atau dicatat (Debit Expense, Credit Liability).
func NewAccruedExpenseEntry(
	id string,
	date time.Time,
	description string,
	expenseAccountID string,
	payableAccountID string,
	amount decimal.Decimal,
) (*JournalEntry, error) {
	if err := validateAdjustmentInput(id, expenseAccountID, payableAccountID, amount); err != nil {
		return nil, err
	}
	return &JournalEntry{
		ID:          id,
		Date:        date,
		Description: description,
		Lines: []JournalLine{
			{AccountID: expenseAccountID, Type: Debit, Amount: amount},
			{AccountID: payableAccountID, Type: Credit, Amount: amount},
		},
	}, nil
}

// NewPrepaidExpenseAdjustmentEntry membuat jurnal penyesuaian untuk porsi beban dibayar di muka
// yang sudah terpakai selama periode berjalan (Debit Expense, Credit Prepaid Asset).
func NewPrepaidExpenseAdjustmentEntry(
	id string,
	date time.Time,
	description string,
	expenseAccountID string,
	prepaidAccountID string,
	usedAmount decimal.Decimal,
) (*JournalEntry, error) {
	if err := validateAdjustmentInput(id, expenseAccountID, prepaidAccountID, usedAmount); err != nil {
		return nil, err
	}
	return &JournalEntry{
		ID:          id,
		Date:        date,
		Description: description,
		Lines: []JournalLine{
			{AccountID: expenseAccountID, Type: Debit, Amount: usedAmount},
			{AccountID: prepaidAccountID, Type: Credit, Amount: usedAmount},
		},
	}, nil
}

// NewAccruedRevenueEntry membuat jurnal penyesuaian untuk pendapatan yang sudah menjadi hak
// namun belum tertagih/tercatat (Debit Receivable Asset, Credit Revenue).
func NewAccruedRevenueEntry(
	id string,
	date time.Time,
	description string,
	receivableAccountID string,
	revenueAccountID string,
	amount decimal.Decimal,
) (*JournalEntry, error) {
	if err := validateAdjustmentInput(id, receivableAccountID, revenueAccountID, amount); err != nil {
		return nil, err
	}
	return &JournalEntry{
		ID:          id,
		Date:        date,
		Description: description,
		Lines: []JournalLine{
			{AccountID: receivableAccountID, Type: Debit, Amount: amount},
			{AccountID: revenueAccountID, Type: Credit, Amount: amount},
		},
	}, nil
}

// NewUnearnedRevenueAdjustmentEntry membuat jurnal penyesuaian untuk pendapatan diterima di muka
// yang sudah terealisasi pada periode berjalan (Debit Unearned Liability, Credit Revenue).
func NewUnearnedRevenueAdjustmentEntry(
	id string,
	date time.Time,
	description string,
	unearnedAccountID string,
	revenueAccountID string,
	earnedAmount decimal.Decimal,
) (*JournalEntry, error) {
	if err := validateAdjustmentInput(id, unearnedAccountID, revenueAccountID, earnedAmount); err != nil {
		return nil, err
	}
	return &JournalEntry{
		ID:          id,
		Date:        date,
		Description: description,
		Lines: []JournalLine{
			{AccountID: unearnedAccountID, Type: Debit, Amount: earnedAmount},
			{AccountID: revenueAccountID, Type: Credit, Amount: earnedAmount},
		},
	}, nil
}

// NewDepreciationEntry membuat jurnal penyusutan aset tetap untuk periode berjalan
// (Debit Depreciation Expense, Credit Accumulated Depreciation).
func NewDepreciationEntry(
	id string,
	date time.Time,
	description string,
	depreciationExpenseID string,
	accumulatedDepreciationID string,
	amount decimal.Decimal,
) (*JournalEntry, error) {
	if err := validateAdjustmentInput(id, depreciationExpenseID, accumulatedDepreciationID, amount); err != nil {
		return nil, err
	}
	return &JournalEntry{
		ID:          id,
		Date:        date,
		Description: description,
		Lines: []JournalLine{
			{AccountID: depreciationExpenseID, Type: Debit, Amount: amount},
			{AccountID: accumulatedDepreciationID, Type: Credit, Amount: amount},
		},
	}, nil
}

// NewAllowanceForDoubtfulAccountsEntry membuat jurnal pembentukan/penambahan penyisihan
// piutang tak tertagih sesuai prinsip konservatisme (Debit Bad Debt Expense, Credit Allowance).
func NewAllowanceForDoubtfulAccountsEntry(
	id string,
	date time.Time,
	description string,
	badDebtExpenseID string,
	allowanceAccountID string,
	amount decimal.Decimal,
) (*JournalEntry, error) {
	if err := validateAdjustmentInput(id, badDebtExpenseID, allowanceAccountID, amount); err != nil {
		return nil, err
	}
	return &JournalEntry{
		ID:          id,
		Date:        date,
		Description: description,
		Lines: []JournalLine{
			{AccountID: badDebtExpenseID, Type: Debit, Amount: amount},
			{AccountID: allowanceAccountID, Type: Credit, Amount: amount},
		},
	}, nil
}

func validateAdjustmentInput(id, debitAccountID, creditAccountID string, amount decimal.Decimal) error {
	if id == "" {
		return fmt.Errorf("ID jurnal penyesuaian tidak boleh kosong")
	}
	if debitAccountID == "" || creditAccountID == "" {
		return fmt.Errorf("akun debit dan kredit tidak boleh kosong")
	}
	if debitAccountID == creditAccountID {
		return fmt.Errorf("akun debit dan kredit tidak boleh sama (%s)", debitAccountID)
	}
	if !amount.GreaterThan(decimal.Zero) {
		return fmt.Errorf("nominal penyesuaian harus lebih besar dari nol, dapat %s", amount.String())
	}
	return nil
}