package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

func TestTheoryPracticeGradesAnswersWithTheSharedKey(t *testing.T) {
	const (
		practiceURL = "/en/courses/ukrainian-accounting/sections/sample-classification/practice"
		solution    = "The workbench is an asset and the unpaid bill is a liability."
		ukSolution  = "Верстак є активом, а неоплачений рахунок — зобов’язанням."
	)
	files := fstest.MapFS{
		"ua/sample-classification/lecture-sample-classification.en.md": {Data: []byte(`{
  "schema_version": 1, "type": "lecture", "id": "sample-classification",
  "version": 1, "jurisdiction": "ukraine", "locale": "en",
  "title": "Classifying business records", "status": "published"
}

## Learning objective

Classify assets and liabilities.

## Explanation

Assets are resources. Liabilities are obligations.

## Example

A workbench is a resource that a business can use.

## Summary

Identify whether the entry describes a resource or an obligation.
`)},
		"ua/sample-classification/lecture-sample-classification.uk.md": {Data: []byte(`{
  "schema_version": 1, "type": "lecture", "id": "sample-classification",
  "version": 1, "jurisdiction": "ukraine", "locale": "uk",
  "title": "Класифікація облікових записів", "status": "published"
}

## Навчальна ціль

Розрізняй активи й зобов’язання.

## Пояснення

Активи — це ресурси. Зобов’язання — це обов’язки підприємства.

## Приклад

Верстак є ресурсом, яким користується підприємство.

## Підсумок

Визначай, чи йдеться про ресурс або зобов’язання.
`)},
		"ua/sample-classification/practice-sample-classification.en.md": {Data: []byte(`{
  "schema_version": 1, "type": "practice-theory", "id": "sample-classification-check",
  "version": 2, "jurisdiction": "ukraine", "locale": "en", "lesson_id": "sample-classification",
  "title": "Classify two entries", "status": "published"
}

## Which item is an asset?

1. An unpaid supplier bill.
2. A workbench the business owns.

## Which item is a liability?

1. An unpaid supplier bill.
2. Money in the business bank account.

<!-- solution -->

` + solution + "\n")},
		"ua/sample-classification/practice-sample-classification.uk.md": {Data: []byte(`{
  "schema_version": 1, "type": "practice-theory", "id": "sample-classification-check",
  "version": 2, "jurisdiction": "ukraine", "locale": "uk", "lesson_id": "sample-classification",
  "title": "Класифікуй дві статті", "status": "published",
  "grading": { "correct_options": [2, 1] }
}

## Що є активом?

1. Неоплачений рахунок постачальника.
2. Верстак, який належить підприємству.

## Що є зобов’язанням?

1. Неоплачений рахунок постачальника.
2. Кошти на банківському рахунку підприємства.

<!-- solution -->

` + ukSolution + "\n")},
	}

	tests := []struct {
		name              string
		answers, selected [2]string
		feedback          [2]string
		score, message    string
	}{
		{name: "both correct", answers: [2]string{"2", "1"}, selected: [2]string{"2", "1"}, feedback: [2]string{"Correct", "Correct"}, score: "Result 2/2"},
		{name: "one correct and one incorrect", answers: [2]string{"2", "2"}, selected: [2]string{"2", "2"}, feedback: [2]string{"Correct", "Incorrect"}, score: "Result 1/2"},
		{name: "both incorrect", answers: [2]string{"1", "2"}, selected: [2]string{"1", "2"}, feedback: [2]string{"Incorrect", "Incorrect"}, score: "Result 0/2"},
		{name: "one unanswered", answers: [2]string{"2", ""}, selected: [2]string{"2", ""}, feedback: [2]string{"Correct", "Unanswered"}, score: "Result 1/2"},
		{name: "empty", message: "Answer at least one question."},
		{name: "choice outside the form", answers: [2]string{"99", "1"}, selected: [2]string{"", "1"}, message: "Choose an option shown for each question you answer."},
	}

	fieldsets := regexp.MustCompile(`(?s)<fieldset\b[^>]*>.*?</fieldset>`)
	radios := regexp.MustCompile(`<input\b[^>]*\btype="radio"[^>]*>`)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := url.Values{"exercise_id": {"sample-classification-check"}, "version": {"2"}}
			for i, answer := range tt.answers {
				if answer != "" {
					values.Set("answer-"+strconv.Itoa(i+1), answer)
				}
			}
			request := httptest.NewRequest(http.MethodPost, practiceURL, strings.NewReader(values.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			request.Header.Set("Accept-Language", "uk")
			response := httptest.NewRecorder()
			newRouter(files).ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("POST %s = %d, want 200", practiceURL, response.Code)
			}

			page := response.Body.String()
			if strings.Contains(page, ukSolution) || strings.Contains(page, "correct_options") {
				t.Error("the response must keep the shared key private and show feedback in English")
			}
			if tt.score != "" {
				if !strings.Contains(page, ">"+tt.score+"<") || !strings.Contains(page, solution) {
					t.Errorf("expected %q and the English solution", tt.score)
				}
			} else if !strings.Contains(page, tt.message) || strings.Contains(page, solution) || strings.Contains(page, ">Result ") {
				t.Errorf("expected %q with the score and solution still hidden", tt.message)
			}

			questions := fieldsets.FindAllString(page, -1)
			if len(questions) != len(tt.answers) {
				t.Fatalf("got %d questions, want %d", len(questions), len(tt.answers))
			}
			for i, question := range questions {
				field := `name="answer-` + strconv.Itoa(i+1) + `"`
				choices := radios.FindAllString(question, -1)
				if len(choices) != 2 {
					t.Errorf("question %d should show two choices", i+1)
				}
				var checked int
				for _, choice := range choices {
					if !strings.Contains(choice, field) {
						t.Errorf("question %d has a choice in the wrong form field", i+1)
					}
					if strings.Contains(choice, " checked") {
						checked++
						if !strings.Contains(choice, `value="`+tt.selected[i]+`"`) {
							t.Errorf("question %d should preserve selection %q, got %s", i+1, tt.selected[i], choice)
						}
					}
				}
				if checked > 1 || (tt.selected[i] != "") != (checked == 1) {
					t.Errorf("question %d has %d checked choices for selection %q", i+1, checked, tt.selected[i])
				}
				if label := tt.feedback[i]; label != "" && !strings.Contains(question, ">"+label+"<") {
					t.Errorf("question %d should show feedback %q", i+1, label)
				}
			}
		})
	}
}
