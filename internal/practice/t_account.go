package practice

import "fmt"

// TAccountAmounts holds the two sides of a T-account in minor currency units.
type TAccountAmounts struct {
	Debit, Credit int64
}

type TAccountEntry struct {
	Side        Side
	AmountMinor int64
}

type TAccountAssessment struct {
	Score int
	Rows  []LineFeedback
}

// GradeTAccount awards one point per correct row, starting with the opening balance.
// An entry with no side and no amount represents a skipped row.
func GradeTAccount(key, answer []TAccountEntry) (TAccountAssessment, error) {
	if len(key) == 0 || len(key) != len(answer) {
		return TAccountAssessment{}, fmt.Errorf("T-account answer has %d rows for a key of %d rows", len(answer), len(key))
	}
	result := TAccountAssessment{Rows: make([]LineFeedback, len(key))}
	for i, expected := range key {
		if !expected.valid() {
			return TAccountAssessment{}, fmt.Errorf("invalid T-account key at row %d", i+1)
		}
		entry := answer[i]
		switch {
		case entry == (TAccountEntry{}):
			result.Rows[i] = Incomplete
		case !entry.valid():
			return TAccountAssessment{}, fmt.Errorf("invalid T-account answer at row %d", i+1)
		case entry.Side != expected.Side:
			result.Rows[i] = WrongSide
		case entry.AmountMinor != expected.AmountMinor:
			result.Rows[i] = WrongAmount
		default:
			result.Rows[i] = Correct
			result.Score++
		}
	}
	return result, nil
}

func (entry TAccountEntry) valid() bool {
	return (entry.Side == Debit || entry.Side == Credit) && entry.AmountMinor >= 0
}

// SummarizeTAccount totals the entries and places the ending balance on its side.
// Opening amounts count towards the balance only.
func SummarizeTAccount(opening TAccountAmounts, entries []TAccountAmounts) (turnover, ending TAccountAmounts) {
	for _, entry := range entries {
		turnover.Debit += entry.Debit
		turnover.Credit += entry.Credit
	}
	remaining := opening.Debit + turnover.Debit - (opening.Credit + turnover.Credit)
	ending = TAccountAmounts{Debit: max(remaining, 0), Credit: max(-remaining, 0)}
	return turnover, ending
}
