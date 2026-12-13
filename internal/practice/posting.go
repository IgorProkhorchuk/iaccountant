package practice

type Side string

const (
	Debit  Side = "debit"
	Credit Side = "credit"
)

type Account string

const (
	Bank     Account = "bank"
	Loan     Account = "loan"
	Capital  Account = "capital"
	Expenses Account = "expenses"
	Cash     Account = "cash"
)

type Line struct {
	Account Account
	Side    Side
	Cents   int64
}

type LineFeedback string

const (
	Correct      LineFeedback = "correct"
	Incomplete   LineFeedback = "incomplete"
	WrongAccount LineFeedback = "wrong_account"
	WrongSide    LineFeedback = "wrong_side"
	WrongAmount  LineFeedback = "wrong_amount"
	Duplicate    LineFeedback = "duplicate"
)

type PostingResult struct {
	Score    int
	Balanced bool
	Lines    [2]LineFeedback
}

// GradeBankLoan evaluates the two rows of the DE-B1 bank loan exercise.
func GradeBankLoan(answer [2]Line) PostingResult {
	expected := [2]Line{
		{Account: Bank, Side: Debit, Cents: 46000},
		{Account: Loan, Side: Credit, Cents: 46000},
	}
	first, second := answer[0], answer[1]
	result := PostingResult{
		Balanced: first.Cents > 0 && first.Cents == second.Cents &&
			((first.Side == Debit && second.Side == Credit) || (first.Side == Credit && second.Side == Debit)),
	}
	var matched [2]bool
	for index, line := range answer {
		if line.Account == "" || line.Side == "" || line.Cents <= 0 {
			result.Lines[index] = Incomplete
			continue
		}

		result.Lines[index] = WrongAccount
		for expectedIndex, correct := range expected {
			if line.Account != correct.Account {
				continue
			}
			switch {
			case line.Side != correct.Side:
				result.Lines[index] = WrongSide
			case line.Cents != correct.Cents:
				result.Lines[index] = WrongAmount
			case matched[expectedIndex]:
				result.Lines[index] = Duplicate
			default:
				result.Lines[index] = Correct
				result.Score++
				matched[expectedIndex] = true
			}
			break
		}
	}
	return result
}
