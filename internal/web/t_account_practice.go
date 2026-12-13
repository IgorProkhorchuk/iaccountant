package web

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"

	"iaccountant/internal/content"
	"iaccountant/internal/practice"
)

type tAccountFormView struct {
	id, version, anchor string
	labels              tAccountLabels
	rows                []tAccountRowView
	message, score      string
	result              *tAccountResultView
	solutionLabel       string
	solution            templ.Component
}

type tAccountRowView struct {
	field, label, debit, credit string
	debitInvalid, creditInvalid bool
	feedback                    string
}

type tAccountResultView struct {
	debitTurnover, creditTurnover string
	debitBalance, creditBalance   string
}

func newTAccountForm(exercise content.Practice, locale string, number int) (tAccountFormView, error) {
	labels := tAccountText(locale)
	source := []byte(exercise.Body)
	document := goldmark.DefaultParser().Parse(text.NewReader(source))
	for node := document.FirstChild(); node != nil; node = node.NextSibling() {
		list, ok := node.(*ast.List)
		if !ok || !list.IsOrdered() {
			continue
		}
		form := tAccountFormView{
			id: exercise.ID, version: strconv.Itoa(exercise.Version), anchor: "t-account-" + strconv.Itoa(number),
			labels: labels, rows: make([]tAccountRowView, list.ChildCount()+1),
		}
		form.rows[0] = tAccountRowView{field: "opening", label: labels.opening}
		for i := 1; i < len(form.rows); i++ {
			form.rows[i] = tAccountRowView{
				field: "entry-" + strconv.Itoa(i),
				label: labels.entry + " " + strconv.Itoa(list.Start+i-1),
			}
		}
		return form, nil
	}
	return tAccountFormView{}, fmt.Errorf("exercise %q: a T-account needs a numbered list of entries", exercise.ID)
}

func (form *tAccountFormView) summarize(values url.Values) []practice.TAccountEntry {
	readAmount := func(field string) (value string, minor int64, invalid bool) {
		value = strings.TrimSpace(values.Get(field))
		if len(values[field]) > 1 {
			return value, 0, true
		}
		if value == "" {
			return "", 0, false
		}
		parsed, ok := parseMinorUnits(value)
		return value, parsed, !ok
	}

	amounts := make([]practice.TAccountAmounts, len(form.rows))
	var entered, invalid bool
	for i := range form.rows {
		row := &form.rows[i]
		row.debit, amounts[i].Debit, row.debitInvalid = readAmount(row.field + "-debit")
		row.credit, amounts[i].Credit, row.creditInvalid = readAmount(row.field + "-credit")
		if row.debit != "" && row.credit != "" {
			row.debitInvalid, row.creditInvalid = true, true
		}
		entered = entered || row.debit != "" || row.credit != ""
		invalid = invalid || row.debitInvalid || row.creditInvalid
	}
	switch {
	case invalid:
		form.message = form.labels.invalid
	case !entered:
		form.message = form.labels.empty
	default:
		turnover, balance := practice.SummarizeTAccount(amounts[0], amounts[1:])
		decimal := form.labels.decimal
		result := tAccountResultView{
			debitTurnover:  formatTAccountAmount(turnover.Debit, decimal),
			creditTurnover: formatTAccountAmount(turnover.Credit, decimal),
		}
		if balance.Debit > 0 {
			result.debitBalance = formatTAccountAmount(balance.Debit, decimal)
		}
		if balance.Credit > 0 {
			result.creditBalance = formatTAccountAmount(balance.Credit, decimal)
		}
		form.result = &result

		answer := make([]practice.TAccountEntry, len(form.rows))
		for i, row := range form.rows {
			switch {
			case row.debit != "":
				answer[i] = practice.TAccountEntry{Side: practice.Debit, AmountMinor: amounts[i].Debit}
			case row.credit != "":
				answer[i] = practice.TAccountEntry{Side: practice.Credit, AmountMinor: amounts[i].Credit}
			}
		}
		return answer
	}
	return nil
}

func (form *tAccountFormView) grade(key []content.TAccountKeyEntry, answer []practice.TAccountEntry, solution string, labels theoryLabels) error {
	expected := make([]practice.TAccountEntry, len(key))
	for i, entry := range key {
		expected[i] = practice.TAccountEntry{Side: practice.Side(entry.Side), AmountMinor: entry.AmountMinor}
	}
	assessment, err := practice.GradeTAccount(expected, answer)
	if err != nil {
		return fmt.Errorf("exercise %q: %w", form.id, err)
	}
	form.score = fmt.Sprintf("%s %d/%d", labels.result, assessment.Score, len(expected))
	form.solutionLabel = labels.solution
	form.solution = markdownComponent(solution)
	for i, outcome := range assessment.Rows {
		row := &form.rows[i]
		switch outcome {
		case practice.Correct:
			row.feedback = labels.correct
		case practice.Incomplete:
			row.feedback = labels.unanswered
		case practice.WrongSide:
			row.feedback = form.labels.wrongSide
		case practice.WrongAmount:
			row.feedback = form.labels.wrongAmount
		}
		if outcome == practice.WrongSide || outcome == practice.WrongAmount {
			row.debitInvalid = row.debit != ""
			row.creditInvalid = row.credit != ""
		}
	}
	return nil
}

func formatTAccountAmount(minor int64, decimal string) string {
	if minor%100 == 0 {
		return strconv.FormatInt(minor/100, 10)
	}
	return fmt.Sprintf("%d%s%02d", minor/100, decimal, minor%100)
}

type tAccountLabels struct {
	debit, credit, opening, entry       string
	debitTurnover, creditTurnover       string
	ending, debitBalance, creditBalance string
	submit, empty, invalid, decimal     string
	wrongSide, wrongAmount              string
}

func tAccountText(locale string) tAccountLabels {
	switch locale {
	case "de":
		return tAccountLabels{
			debit: "Soll", credit: "Haben", opening: "Anfangssaldo", entry: "Buchung",
			debitTurnover: "Sollumsatz", creditTurnover: "Habenumsatz",
			ending: "Endsaldo", debitBalance: "Endsaldo im Soll", creditBalance: "Endsaldo im Haben",
			submit: "Prüfen", empty: "Trage mindestens einen Betrag ein.",
			invalid: "Trage pro Zeile einen nichtnegativen Betrag in nur eine Spalte ein. Verwende höchstens zwei Nachkommastellen.", decimal: ",",
			wrongSide: "Falsche Kontoseite", wrongAmount: "Falscher Betrag",
		}
	case "en":
		return tAccountLabels{
			debit: "Debit", credit: "Credit", opening: "Opening balance", entry: "Transaction",
			debitTurnover: "Debit turnover", creditTurnover: "Credit turnover",
			ending: "Ending balance", debitBalance: "Closing debit balance", creditBalance: "Closing credit balance",
			submit: "Check", empty: "Enter at least one amount.",
			invalid: "Enter a nonnegative amount in just one column per row. Use at most two decimal places.", decimal: ".",
			wrongSide: "Wrong side", wrongAmount: "Incorrect amount",
		}
	default:
		return tAccountLabels{
			debit: "Дебет", credit: "Кредит", opening: "Початкове сальдо", entry: "Операція №",
			debitTurnover: "Дебетовий оборот", creditTurnover: "Кредитовий оборот",
			ending: "Кінцеве сальдо", debitBalance: "Кінцеве сальдо за дебетом", creditBalance: "Кінцеве сальдо за кредитом",
			submit: "Перевірити", empty: "Введи хоча б одну суму.",
			invalid: "Вводь невід’ємну суму лише в одну колонку кожного рядка. Використовуй до двох знаків після коми.", decimal: ",",
			wrongSide: "Неправильна сторона", wrongAmount: "Неправильна сума",
		}
	}
}
