package web

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestStartLearningCarriesEnglishToCountrySelection(t *testing.T) {
	router := NewRouter()
	home := getLearningPage(t, router, "/en", "de-DE")
	if !strings.Contains(home, `href="/en/courses"`) || !strings.Contains(home, "Start learning") {
		t.Fatal("the English homepage should offer an English Start learning link")
	}

	picker := getLearningPage(t, router, "/en/courses", "de-DE")
	for _, target := range []string{
		`<html lang="en">`, "Choose which country’s accounting rules to study",
		`href="/en/courses/german-accounting/languages"`, `href="/en/courses/ukrainian-accounting"`, "Germany", "Ukraine",
	} {
		if !strings.Contains(picker, target) {
			t.Errorf("the country picker should contain %q", target)
		}
	}
}

func TestGermanyOffersSupportedCourseLanguagesBeforeShowingContents(t *testing.T) {
	router := NewRouter()
	choice := getLearningPage(t, router, "/en/courses/german-accounting/languages", "en")
	for _, expected := range []string{
		`<html lang="en">`, "available in German and Ukrainian",
		`href="/de/courses/german-accounting"`, `href="/uk/courses/german-accounting"`, "Deutsch", "Українська",
	} {
		if !strings.Contains(choice, expected) {
			t.Errorf("the course language picker should contain %q", expected)
		}
	}
	if strings.Contains(choice, "/en/courses/german-accounting/sections/") {
		t.Error("English learners must choose a supported language before opening a German course section")
	}
}

func TestCourseContentsLinkToTheoryInTheCourseLanguage(t *testing.T) {
	germanSections := [3]string{"documents-inventory-and-balance", "debits-and-credits", "income-expenses-and-closing"}
	ukrainianSections := [3]string{"source-documents-and-registers", "chart-of-accounts-and-double-entry", "trial-balance-and-balance-sheet"}
	tests := []struct {
		path, lang string
		titles     [3]string
		slugs      [3]string
	}{
		{"/uk/courses/german-accounting", "uk", [3]string{"Документи, інвентаризація та баланс", "Дебет і кредит", "Доходи, витрати та закриття рахунків"}, germanSections},
		{"/de/courses/german-accounting", "de", [3]string{"Belege, Inventur und Bilanz", "Soll und Haben", "Erträge, Aufwendungen und Kontenabschluss"}, germanSections},
		{"/uk/courses/ukrainian-accounting", "uk", [3]string{"Первинні документи й регістри", "План рахунків та подвійний запис", "Оборотно-сальдова відомість і баланс"}, ukrainianSections},
		{"/de/courses/ukrainian-accounting", "de", [3]string{"Belege und Buchungsregister", "Kontenplan und doppelte Buchführung", "Summen- und Saldenliste und Bilanz"}, ukrainianSections},
		{"/en/courses/ukrainian-accounting", "en", [3]string{"Source documents and registers", "The chart of accounts and double entry", "The trial balance and balance sheet"}, ukrainianSections},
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
			for i, slug := range tt.slugs {
				path := tt.path + "/sections/" + slug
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
