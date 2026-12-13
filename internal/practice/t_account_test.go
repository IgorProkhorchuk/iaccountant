package practice

import (
	"slices"
	"testing"
)

func TestGradeTAccountScoresEachEnteredRow(t *testing.T) {
	opening := TAccountEntry{Side: Debit, AmountMinor: 12000}
	receipt := TAccountEntry{Side: Debit, AmountMinor: 4500}
	payment := TAccountEntry{Side: Credit, AmountMinor: 3000}
	key := []TAccountEntry{opening, receipt, payment}
	tests := []struct {
		name   string
		answer []TAccountEntry
		score  int
		rows   []LineFeedback
	}{
		{"all correct", slices.Clone(key), 3, []LineFeedback{Correct, Correct, Correct}},
		{"wrong payment by one minor unit", []TAccountEntry{opening, receipt, {Side: Credit, AmountMinor: 3001}},
			2, []LineFeedback{Correct, Correct, WrongAmount}},
		{"opening amount on the wrong side", []TAccountEntry{{Side: Credit, AmountMinor: 12000}, receipt, payment},
			2, []LineFeedback{WrongSide, Correct, Correct}},
		{"skipped receipt", []TAccountEntry{opening, {}, payment}, 2, []LineFeedback{Correct, Incomplete, Correct}},
		{"same ending balance with all entries wrong", []TAccountEntry{
			{Side: Debit, AmountMinor: 10000}, {Side: Debit, AmountMinor: 5000}, {Side: Credit, AmountMinor: 1500},
		}, 0, []LineFeedback{WrongAmount, WrongAmount, WrongAmount}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GradeTAccount(key, tt.answer)
			if err != nil {
				t.Fatal(err)
			}
			if got.Score != tt.score || !slices.Equal(got.Rows, tt.rows) {
				t.Errorf("got score %d and rows %v, want score %d and rows %v", got.Score, got.Rows, tt.score, tt.rows)
			}
		})
	}
}
