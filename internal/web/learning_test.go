package web

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestStartLearningCarriesEnglishToCountrySelection(t *testing.T) {
	tests := []struct{ name, homepage, browserLanguage string }{
		{"browser default", "/", "en-GB,de;q=0.5"},
		{"manual choice", "/?lang=en", "de-DE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter()
			home := getLearningPage(t, router, tt.homepage, tt.browserLanguage)
			if !strings.Contains(home, `href="/learn?lang=en"`) || !strings.Contains(home, "Start learning") {
				t.Fatal("the English homepage should offer an English Start learning link")
			}

			picker := getLearningPage(t, router, "/learn?lang=en", tt.browserLanguage)
			for _, target := range []string{
				`<html lang="en">`, "Choose which country’s accounting rules to study",
				`href="/de/en"`, `href="/ua/en"`, "Germany", "Ukraine",
			} {
				if !strings.Contains(picker, target) {
					t.Errorf("the country picker should contain %q", target)
				}
			}
		})
	}
}

func TestGermanyOffersSupportedCourseLanguagesBeforeShowingContents(t *testing.T) {
	router := NewRouter()
	choice := getLearningPage(t, router, "/de/en", "en")
	for _, expected := range []string{
		`<html lang="en">`, "available in German and Ukrainian",
		`href="/de/de"`, `href="/de/uk"`, "Deutsch", "Українська",
	} {
		if !strings.Contains(choice, expected) {
			t.Errorf("the course language picker should contain %q", expected)
		}
	}
	if strings.Contains(choice, "/de/en/sections/") {
		t.Error("English learners must choose a supported language before opening a German course section")
	}
}

func TestCourseContentsLinkToTheoryInTheCourseLanguage(t *testing.T) {
	tests := []struct {
		path, lang string
		titles     [3]string
	}{
		{"/de/uk", "uk", [3]string{"Документи, інвентаризація та баланс", "Дебет і кредит", "Доходи, витрати та закриття рахунків"}},
		{"/de/de", "de", [3]string{"Belege, Inventur und Bilanz", "Soll und Haben", "Erträge, Aufwendungen und Kontenabschluss"}},
		{"/ua/uk", "uk", [3]string{"Первинні документи й регістри", "План рахунків та подвійний запис", "Оборотно-сальдова відомість і баланс"}},
		{"/ua/de", "de", [3]string{"Belege und Buchungsregister", "Kontenplan und doppelte Buchführung", "Summen- und Saldenliste und Bilanz"}},
		{"/ua/en", "en", [3]string{"Source documents and registers", "The chart of accounts and double entry", "The trial balance and balance sheet"}},
	}
	theoryParagraph := regexp.MustCompile(`class="theory-copy"\s*>\s*<p>\s*[^<\s]`)

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			router := NewRouter()
			contents := getLearningPage(t, router, tt.path, "en")
			languageAttribute := `<html lang="` + tt.lang + `">`
			if !strings.Contains(contents, languageAttribute) {
				t.Errorf("course contents should be in %s", tt.lang)
			}
			for i, section := range []string{"a", "b", "c"} {
				path := tt.path + "/sections/" + section
				title := tt.titles[i]
				if !strings.Contains(contents, `href="`+path+`"`) || !strings.Contains(contents, title) {
					t.Errorf("contents should link to %s for %q", path, title)
				}

				theory := getLearningPage(t, router, path, "en")
				if !strings.Contains(theory, languageAttribute) || !strings.Contains(theory, title) ||
					!strings.Contains(theory, `id="section-theory"`) || !theoryParagraph.MatchString(theory) {
					t.Errorf("%s should contain theory for %q in %s", path, title, tt.lang)
				}
			}
		})
	}
}

func getLearningPage(t *testing.T, router http.Handler, path, language string) string {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("Accept-Language", language)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", path, response.Code)
	}
	return response.Body.String()
}
