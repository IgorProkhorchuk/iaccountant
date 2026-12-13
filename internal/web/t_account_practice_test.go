package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestTAccountPracticeAcceptsEntriesAndShowsBalances(t *testing.T) {
	const (
		practiceURL = "/uk/courses/ukrainian-accounting/sections/sample-account/practice"
		exerciseID  = "sample-account-practice"
		solution    = "За дебетом залишилося 135 грн."
	)
	files := fstest.MapFS{
		"ua/sample-account/lecture-sample-account.uk.md": {Data: []byte(`{
  "schema_version": 1, "type": "lecture", "id": "sample-account", "version": 1,
  "jurisdiction": "ukraine", "locale": "uk", "title": "Рух коштів", "status": "published"
}

## Пояснення

Рознеси надходження й списання за рахунком «Банк».
`)},
		"ua/sample-account/practice-sample-account.uk.md": {Data: []byte(`{
  "schema_version": 1, "type": "t-account-cycle", "id": "` + exerciseID + `", "version": 1,
  "jurisdiction": "ukraine", "locale": "uk", "title": "Рух коштів за день",
  "status": "published", "lesson_id": "sample-account"
}

На початку дня на рахунку «Банк» було 120 грн.

1. Отримали 45 грн від клієнта.
2. Сплатили 30 грн за матеріали.

<!-- solution -->

` + solution + "\n")},
	}
	router := newRouter(files)

	t.Run("shows debit and credit inputs with the task", func(t *testing.T) {
		page := getLearningPage(t, router, practiceURL, "uk")
		form := regexp.MustCompile(`(?is)<form\b[^>]*\bmethod="post"[^>]*>.*?</form>`).FindString(page)
		if form == "" {
			t.Fatal("practice page should show a form for entering T-account amounts")
		}
		columns := regexp.MustCompile(`(?s)<th\b[^>]*>\s*Дебет[^<]*</th>.*?<th\b[^>]*>\s*Кредит[^<]*</th>`)
		if !columns.MatchString(form) {
			t.Error("the form should show debit on the left and credit on the right")
		}
		rows := regexp.MustCompile(`(?s)<tr\b[^>]*>.*?</tr>`).FindAllString(form, -1)
		for _, row := range []string{"opening", "entry-1", "entry-2"} {
			cells := regexp.MustCompile(`(?s)<input\b[^>]*\bname="` + row + `-debit"[^>]*>.*?` +
				`<input\b[^>]*\bname="` + row + `-credit"[^>]*>`)
			if !slices.ContainsFunc(rows, cells.MatchString) {
				t.Errorf("row %q should offer inputs for both debit and credit", row)
			}
		}
		if !strings.Contains(page, "Отримали 45 грн від клієнта") || strings.Contains(page, solution) {
			t.Error("before submission the page should show the task and withhold the solution")
		}
	})

	for _, tt := range []struct {
		name, openingDebit, openingCredit, endingSide, ending string
	}{
		{"shows debit balance for the given entries", "120", "", "дебетом", "135"},
		{"shows credit balance when the learner puts the opening amount on credit", "", "120", "кредитом", "105"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			values := url.Values{
				"exercise_id": {exerciseID}, "version": {"1"},
				"opening-debit": {tt.openingDebit}, "opening-credit": {tt.openingCredit},
				"entry-1-debit": {"45"}, "entry-1-credit": {""},
				"entry-2-debit": {""}, "entry-2-credit": {"30"},
			}
			request := httptest.NewRequest(http.MethodPost, practiceURL, strings.NewReader(values.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("submitting the T-account returned HTTP %d, want %d", response.Code, http.StatusOK)
			}
			page := response.Body.String()
			for _, result := range []struct{ label, amount string }{
				{"Дебетовий оборот", "45"},
				{"Кредитовий оборот", "30"},
				{"Кінцеве сальдо за " + tt.endingSide, tt.ending},
			} {
				output := regexp.MustCompile(`<output\b[^>]*\baria-label="` + regexp.QuoteMeta(result.label) +
					`"[^>]*>\s*` + result.amount + `(?:[\s\x{00a0}]+грн)?\s*</output>`)
				if !output.MatchString(page) {
					t.Errorf("expected %s to show %s грн", result.label, result.amount)
				}
			}
			for name, amount := range map[string]string{
				"opening-debit": tt.openingDebit, "opening-credit": tt.openingCredit,
				"entry-1-debit": "45", "entry-2-credit": "30",
			} {
				if amount == "" {
					continue
				}
				input := regexp.MustCompile(`<input\b[^>]*\bname="` + name + `"[^>]*>`).FindString(page)
				if !strings.Contains(input, `value="`+amount+`"`) {
					t.Errorf("the form should keep the entered value %s in %s", amount, name)
				}
			}
			if !strings.Contains(page, "Δ") {
				t.Error("the completed T-account should mark the ending balance with Δ")
			}
		})
	}
}
