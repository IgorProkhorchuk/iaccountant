package web

import (
	"strings"
	"testing"
)

func TestLanguageMenuKeepsTheCurrentLearningContext(t *testing.T) {
	tests := []struct {
		path  string
		links []string
	}{
		{"/en", []string{"/uk", "/de"}},
		{"/en/courses", []string{"/uk/courses", "/de/courses"}},
		{"/en/courses/german-accounting/languages", []string{
			"/uk/courses/german-accounting/languages", "/de/courses/german-accounting/languages",
		}},
		{"/uk/courses/german-accounting", []string{
			"/de/courses/german-accounting", "/en/courses/german-accounting/languages",
		}},
		{"/de/courses/ukrainian-accounting/sections/chart-of-accounts-and-double-entry", []string{
			"/uk/courses/ukrainian-accounting/sections/chart-of-accounts-and-double-entry",
			"/en/courses/ukrainian-accounting/sections/chart-of-accounts-and-double-entry",
		}},
		{"/uk/courses/german-accounting/sections/debits-and-credits", []string{
			"/de/courses/german-accounting/sections/debits-and-credits",
		}},
		{bankLoanExercisePath, nil},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			page := getLearningPage(t, NewRouter(), tt.path, "")
			header, _, hasHeader := strings.Cut(page, "</header>")
			_, menu, hasMenu := strings.Cut(header, `<nav class="language-switch"`)
			menu, _, hasMenuEnd := strings.Cut(menu, "</nav>")
			if !hasHeader || !hasMenu || !hasMenuEnd || !strings.Contains(menu, "<summary") {
				t.Fatal("expected a language control in the page header")
			}
			if strings.Count(menu, `aria-current="true"`) != 1 {
				t.Error("expected exactly one selected language")
			}
			if strings.Count(menu, "href=") != len(tt.links) {
				t.Errorf("expected %d selectable languages", len(tt.links))
			}
			for _, link := range tt.links {
				if !strings.Contains(menu, `href="`+link+`"`) {
					t.Errorf("missing language link to %s", link)
				}
			}
			if strings.Count(menu, "<li>") != len(tt.links)+1 {
				t.Error("expected only the current language and languages with working links")
			}
		})
	}
}
