package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPostingForm(t *testing.T) {
	const exerciseURL = "/uk/exercises/german-bank-loan-posting"
	router := NewRouter()
	answer := url.Values{
		"line1-account": {"bank"},
		"line1-side":    {"debit"},
		"line1-amount":  {"460,00"},
		"line2-account": {"loan"},
		"line2-side":    {"credit"},
		"line2-amount":  {"460.00"},
	}

	post := func(values url.Values) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(http.MethodPost, exerciseURL, strings.NewReader(values.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Set("X-Exercise-Fragment", "1")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("POST %s = %d, want 200", exerciseURL, response.Code)
		}
		return response
	}

	response := post(answer)
	body := response.Body.String()
	if !strings.Contains(body, "Результат 2/2") || !strings.Contains(body, `value="460,00"`) {
		t.Errorf("the submitted answer and full score were not shown")
	}
	if strings.Contains(body, "<!doctype html>") || response.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("expected a non-cacheable HTML fragment")
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, exerciseURL, nil))
	body = response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, "<form") ||
		strings.Contains(body, `id="posting-score"`) || strings.Contains(body, `value="460,00"`) {
		t.Errorf("GET should show a fresh form after grading")
	}

	answer.Set("line2-amount", "460.001")
	body = post(answer).Body.String()
	if !strings.Contains(body, `aria-describedby="line2-amount-error"`) || strings.Contains(body, `id="posting-score"`) {
		t.Errorf("an amount with fractional cents should show a field error without a score")
	}

	body = post(nil).Body.String()
	if !strings.Contains(body, "Заповни хоча б один рядок") || strings.Contains(body, `id="posting-score"`) {
		t.Errorf("an empty submission should show a message without a score")
	}
}
