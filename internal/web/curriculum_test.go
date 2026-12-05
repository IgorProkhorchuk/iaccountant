package web

import (
	"strings"
	"testing"
)

func TestCourseContentsShowsOneListOfSectionsWithoutReleaseLabels(t *testing.T) {
	tests := []struct {
		path, firstTopic, laterTopic, releaseLabel string
		sectionCount                               int
	}{
		{"/uk/courses/german-accounting", "кошти в дорозі", "Оцінка запасів", "Заплановані модулі", 7},
		{"/de/courses/german-accounting", "Geldtransit", "grenzüberschreitender Handel", "Geplante Module", 7},
		{"/uk/courses/ukrainian-accounting", "Облікові регістри", "виправлення помилок", "Заплановані модулі", 6},
		{"/de/courses/ukrainian-accounting", "Unterkonto", "Anschaffungswert", "Geplante Module", 6},
		{"/en/courses/ukrainian-accounting", "Cash in transit", "corporate income tax", "Planned modules", 6},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			body := getLearningPage(t, NewRouter(), tt.path, "")
			if strings.Contains(body, tt.releaseLabel) ||
				strings.Contains(body, "course-basics") || strings.Contains(body, "course-planned") {
				t.Error("course contents should not show release labels or their navigation")
			}
			if strings.Count(body, `<ol class="learning-options section-list">`) != 1 {
				t.Error("expected one continuous list of course sections")
			}
			_, contents, hasMain := strings.Cut(body, "<main")
			contents, _, hasMainEnd := strings.Cut(contents, "</main>")
			if !hasMain || !hasMainEnd {
				t.Fatal("expected the course outline in the main content area")
			}
			if strings.Contains(contents, "<details") {
				t.Error("the topic lists should be visible without expanding a control")
			}
			lowerBody := strings.ToLower(body)
			if strings.Count(body, `class="outline-topics"`) != tt.sectionCount ||
				!strings.Contains(lowerBody, strings.ToLower(tt.firstTopic)) ||
				!strings.Contains(lowerBody, strings.ToLower(tt.laterTopic)) {
				t.Error("expected a topic list in each course section")
			}
			if strings.Count(body, `href="`+tt.path+`/sections/`) != 3 {
				t.Error("only sections with published theory should have links")
			}
		})
	}
}
