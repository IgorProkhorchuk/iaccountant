package web

import (
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"iaccountant/internal/practice"
)

type accountOption struct {
	id    practice.Account
	label string
}

var bankLoanAccounts = []accountOption{
	{practice.Bank, "Банк"},
	{practice.Loan, "Банківська позика"},
	{practice.Capital, "Власний капітал"},
	{practice.Expenses, "Витрати"},
	{practice.Cash, "Каса"},
}

type postingForm struct {
	Rows   [2]postingRow
	Error  string
	Result *practice.PostingResult
}

type postingRow struct {
	Account      practice.Account
	Side         practice.Side
	Amount       string
	AccountError bool
	SideError    bool
	AmountError  bool
}

func renderLesson(w http.ResponseWriter, r *http.Request, form postingForm) {
	w.Header().Set("Cache-Control", "no-store")
	component := postingFormView(form)
	if r.Header.Get("X-Exercise-Fragment") != "1" {
		menu := pageLanguageMenu("uk", func(lang string) string {
			if lang == "uk" {
				return bankLoanExercisePath
			}
			return ""
		})
		component = lessonDEB1(form, menu)
	}
	templ.Handler(component).ServeHTTP(w, r)
}

func gradePosting(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Не вдалося прочитати відповідь.", http.StatusBadRequest)
		return
	}

	var form postingForm
	var answer [2]practice.Line
	var entered, invalid bool
	for i := range form.Rows {
		prefix := "line" + strconv.Itoa(i+1)
		row := postingRow{
			Account: practice.Account(r.PostForm.Get(prefix + "-account")),
			Side:    practice.Side(r.PostForm.Get(prefix + "-side")),
			Amount:  strings.TrimSpace(r.PostForm.Get(prefix + "-amount")),
		}
		entered = entered || row.Account != "" || row.Side != "" || row.Amount != ""
		row.AccountError = row.Account != "" && !slices.ContainsFunc(bankLoanAccounts, func(option accountOption) bool {
			return option.id == row.Account
		})
		row.SideError = row.Side != "" && row.Side != practice.Debit && row.Side != practice.Credit

		var cents int64
		if row.Amount != "" {
			var ok bool
			cents, ok = parseMinorUnits(row.Amount)
			row.AmountError = !ok || cents == 0
		}
		invalid = invalid || row.AccountError || row.SideError || row.AmountError
		form.Rows[i] = row
		answer[i] = practice.Line{Account: row.Account, Side: row.Side, Cents: cents}
	}

	switch {
	case !entered:
		form.Error = "Заповни хоча б один рядок, щоб перевірити відповідь."
	case invalid:
		form.Error = "Виправ позначені поля й перевір відповідь ще раз."
	default:
		result := practice.GradeBankLoan(answer)
		form.Result = &result
	}

	renderLesson(w, r, form)
}

func parseMinorUnits(amount string) (int64, bool) {
	whole, fraction, hasSeparator := strings.Cut(strings.ReplaceAll(amount, ",", "."), ".")
	units, err := strconv.ParseUint(whole, 10, 32)
	if err != nil {
		return 0, false
	}
	minor := int64(units) * 100
	if hasSeparator {
		if len(fraction) == 1 {
			fraction += "0"
		}
		if len(fraction) != 2 {
			return 0, false
		}
		decimal, err := strconv.ParseUint(fraction, 10, 8)
		if err != nil {
			return 0, false
		}
		minor += int64(decimal)
	}
	return minor, true
}

func lineExplanation(feedback practice.LineFeedback, account practice.Account) string {
	switch feedback {
	case practice.Correct:
		if account == practice.Bank {
			return "Правильно. Кошти на рахунку збільшилися, тому банк записуємо в дебет."
		}
		return "Правильно. Борг перед банком збільшився, тому позику записуємо в кредит."
	case practice.Incomplete:
		return "Заповни рахунок, сторону й суму цього рядка."
	case practice.WrongAccount:
		return "Цей рахунок не відображає надходження коштів або зобов’язання за позикою."
	case practice.WrongSide:
		if account == practice.Bank {
			return "Кошти на рахунку збільшуються. Для збільшення активу обери дебет."
		}
		return "Борг перед банком збільшується. Для збільшення зобов’язання обери кредит."
	case practice.WrongAmount:
		return "Сума цього рядка має дорівнювати сумі отриманої позики, 460 EUR."
	case practice.Duplicate:
		return "Цей рядок уже зараховано. Другий рядок має відобразити іншу сторону операції."
	default:
		return ""
	}
}
