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

func TestTAccountPracticeShowsScoreAndExplainsTheIncorrectRow(t *testing.T) {
	const (
		practiceURL = "/uk/courses/ukrainian-accounting/sections/sample-ledger/practice"
		solution    = "Оплату постачальнику на 30 грн записуємо за кредитом."
	)
	router := newRouter(fstest.MapFS{
		"ua/sample-ledger/lecture-sample-ledger.uk.md": {Data: []byte(`{
  "schema_version": 1, "type": "lecture", "id": "sample-ledger", "version": 1,
  "jurisdiction": "ukraine", "locale": "uk", "title": "Рахунок коштів", "status": "published"
}

Запиши надходження й списання за рахунком «Банк».
`)},
		"ua/sample-ledger/practice-sample-ledger.uk.md": {Data: []byte(`{
  "schema_version": 1, "type": "t-account-cycle", "id": "sample-ledger-practice", "version": 1,
  "jurisdiction": "ukraine", "locale": "uk", "title": "Рахунок «Банк» за день",
  "status": "published", "lesson_id": "sample-ledger",
  "grading": {
    "opening_balance": { "side": "debit", "amount_minor": 12000 },
    "entries": [
      { "side": "debit", "amount_minor": 4500 },
      { "side": "credit", "amount_minor": 3000 }
    ]
  }
}

Початкове сальдо рахунку «Банк» становить 120 грн.

1. Отримали 45 грн від клієнта.
2. Сплатили 30 грн постачальнику.

<!-- solution -->

` + solution + "\n")},
	})

	t.Run("before submission", func(t *testing.T) {
		page := getLearningPage(t, router, practiceURL, "uk")
		for _, hidden := range []string{solution, "amount_minor", "Результат "} {
			if strings.Contains(page, hidden) {
				t.Errorf("the unsubmitted form should withhold %q", hidden)
			}
		}
	})

	for _, tt := range []struct{ name, payment, score, feedback string }{
		{"correct amounts", "30", "Результат 3/3", "Правильно"},
		{"incorrect payment despite correct side", "31", "Результат 2/3", "Неправильна сума"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			values := url.Values{
				"exercise_id": {"sample-ledger-practice"}, "version": {"1"},
				"opening-debit": {"120"}, "entry-1-debit": {"45"}, "entry-2-credit": {tt.payment},
			}
			request := httptest.NewRequest(http.MethodPost, practiceURL, strings.NewReader(values.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("submitting the exercise returned HTTP %d, want 200", response.Code)
			}
			page := response.Body.String()
			if !strings.Contains(page, tt.score) {
				t.Errorf("the submitted form should show %q", tt.score)
			}
			rows := regexp.MustCompile(`(?s)<tr\b[^>]*>.*?</tr>`).FindAllString(page, -1)
			if !slices.ContainsFunc(rows, func(row string) bool {
				return strings.Contains(row, `name="entry-2-credit"`) && strings.Contains(row, tt.feedback)
			}) {
				t.Errorf("the payment row should show %q", tt.feedback)
			}
			if !strings.Contains(page, solution) || strings.Contains(page, "amount_minor") {
				t.Error("the graded attempt should show the explanation and keep the raw key on the server")
			}
		})
	}
}
