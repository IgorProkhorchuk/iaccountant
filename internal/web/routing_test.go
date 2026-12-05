package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEntryRedirectsToPreferredHomepage(t *testing.T) {
	tests := []struct{ acceptLanguage, want string }{
		{"fr-FR, en;q=0.5, de-DE;q=0.9", "/de"},
		{"de;q=0, en-GB;q=0.7", "/en"},
		{"pl-PL,fr;q=0.5", "/uk"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.Header.Set("Accept-Language", tt.acceptLanguage)
			response := httptest.NewRecorder()
			NewRouter().ServeHTTP(response, request)

			if response.Code != http.StatusFound || response.Header().Get("Location") != tt.want {
				t.Errorf("GET / with Accept-Language %q = %d, Location %q; want 302, Location %q",
					tt.acceptLanguage, response.Code, response.Header().Get("Location"), tt.want)
			}
			if !strings.Contains(response.Header().Get("Vary"), "Accept-Language") {
				t.Error("the entry redirect varies by Accept-Language")
			}
		})
	}
}

func TestLegacyPageURLsRedirectToCanonicalPages(t *testing.T) {
	tests := []struct{ old, canonical string }{
		{"/?lang=en", "/en"},
		{"/learn?lang=de", "/de/courses"},
		{"/de/uk", "/uk/courses/german-accounting"},
		{"/de/de", "/de/courses/german-accounting"},
		{"/de/en", "/en/courses/german-accounting/languages"},
		{"/ua/uk", "/uk/courses/ukrainian-accounting"},
		{"/ua/de", "/de/courses/ukrainian-accounting"},
		{"/ua/en", "/en/courses/ukrainian-accounting"},
		{"/de/uk/sections/b", "/uk/courses/german-accounting/sections/debits-and-credits"},
		{"/ua/en/sections/c", "/en/courses/ukrainian-accounting/sections/trial-balance-and-balance-sheet"},
		{"/de/uk/lessons/de-b1", "/uk/exercises/german-bank-loan-posting"},
	}

	for _, tt := range tests {
		t.Run(tt.old, func(t *testing.T) {
			response := httptest.NewRecorder()
			NewRouter().ServeHTTP(response, httptest.NewRequest(http.MethodGet, tt.old, nil))
			if response.Code != http.StatusPermanentRedirect || response.Header().Get("Location") != tt.canonical {
				t.Errorf("GET %s = %d, Location %q; want 308, Location %q",
					tt.old, response.Code, response.Header().Get("Location"), tt.canonical)
			}
		})
	}
}

func TestLegacyExerciseSubmissionUsesMethodPreservingRedirect(t *testing.T) {
	const old = "/de/uk/lessons/de-b1"
	const canonical = "/uk/exercises/german-bank-loan-posting"
	request := httptest.NewRequest(http.MethodPost, old, strings.NewReader("line1-account=bank"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, request)
	if response.Code != http.StatusPermanentRedirect || response.Header().Get("Location") != canonical {
		t.Errorf("POST %s = %d, Location %q; want method-preserving 308 to %s",
			old, response.Code, response.Header().Get("Location"), canonical)
	}
}

func TestEnglishGermanCourseURLLeadsToLanguageSelection(t *testing.T) {
	const path = "/en/courses/german-accounting"
	response := httptest.NewRecorder()
	NewRouter().ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	if response.Code != http.StatusFound || response.Header().Get("Location") != path+"/languages" {
		t.Errorf("GET %s = %d, Location %q; want 302 to the language selection",
			path, response.Code, response.Header().Get("Location"))
	}
}
