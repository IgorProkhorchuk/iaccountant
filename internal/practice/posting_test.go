package practice

import "testing"

func TestGradeBankLoan(t *testing.T) {
	bank := Line{Account: Bank, Side: Debit, Cents: 46000}
	loan := Line{Account: Loan, Side: Credit, Cents: 46000}
	tests := []struct {
		name   string
		answer [2]Line
		want   PostingResult
	}{
		{
			name:   "correct",
			answer: [2]Line{bank, loan},
			want:   PostingResult{Score: 2, Balanced: true, Lines: [2]LineFeedback{Correct, Correct}},
		},
		{
			name:   "reverse order",
			answer: [2]Line{loan, bank},
			want:   PostingResult{Score: 2, Balanced: true, Lines: [2]LineFeedback{Correct, Correct}},
		},
		{
			name:   "one wrong account",
			answer: [2]Line{bank, {Account: Capital, Side: Credit, Cents: 46000}},
			want:   PostingResult{Score: 1, Balanced: true, Lines: [2]LineFeedback{Correct, WrongAccount}},
		},
		{
			name: "both accounts wrong",
			answer: [2]Line{
				{Account: Expenses, Side: Debit, Cents: 46000},
				{Account: Cash, Side: Credit, Cents: 46000},
			},
			want: PostingResult{Balanced: true, Lines: [2]LineFeedback{WrongAccount, WrongAccount}},
		},
		{
			name:   "one cent off",
			answer: [2]Line{bank, {Account: Loan, Side: Credit, Cents: 45999}},
			want:   PostingResult{Score: 1, Lines: [2]LineFeedback{Correct, WrongAmount}},
		},
		{
			name:   "wrong side",
			answer: [2]Line{bank, {Account: Loan, Side: Debit, Cents: 46000}},
			want:   PostingResult{Score: 1, Lines: [2]LineFeedback{Correct, WrongSide}},
		},
		{
			name:   "duplicate row",
			answer: [2]Line{bank, bank},
			want:   PostingResult{Score: 1, Lines: [2]LineFeedback{Correct, Duplicate}},
		},
		{
			name:   "missing row",
			answer: [2]Line{bank, {}},
			want:   PostingResult{Score: 1, Lines: [2]LineFeedback{Correct, Incomplete}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GradeBankLoan(tt.answer); got != tt.want {
				t.Errorf("GradeBankLoan() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
