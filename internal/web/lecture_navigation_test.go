package web

import (
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

func TestMarkdownLectureLinksContentsToPracticeInCourseLanguage(t *testing.T) {
	const (
		courseURL   = "/en/courses/ukrainian-accounting"
		topic       = "assets-and-balance-sheet"
		theoryURL   = courseURL + "/sections/" + topic
		practiceURL = theoryURL + "/practice"
	)
	files := fstest.MapFS{
		"ua/" + topic + "/lecture-" + topic + ".en.md": {Data: []byte(`{
  "schema_version": 1,
  "type": "lecture",
  "id": "sample-assets",
  "version": 1,
  "jurisdiction": "ukraine",
  "locale": "en",
  "title": "Identifying business assets",
  "status": "published"
}

## Learning objective

Identify an asset used in the business.

## Explanation

A desk owned by the business is an **asset**.

## Example

A workshop owns a desk and owes money to a supplier. The desk is an asset. The unpaid bill is a liability.

### Sample account {.t-account}

| Assets | Liabilities |
| --- | --- |
| Desk | Supplier bill |

## Summary

Identify the asset and the obligation separately.
`)},
		"ua/" + topic + "/practice-" + topic + ".en.md": {Data: []byte(`{
  "schema_version": 1,
  "type": "practice-theory",
  "id": "sample-assets-practice",
  "lesson_id": "sample-assets",
  "version": 1,
  "jurisdiction": "ukraine",
  "locale": "en",
  "title": "Identify the asset",
  "status": "published",
  "grading": { "correct_options": [1] }
}

## Which item is an asset?

1. A desk the business owns.
2. An unpaid supplier bill.

<!-- hint -->

Think about what the business owns and what it owes.

<!-- solution -->

Ownership of the desk makes it a resource of the business.
`)},
	}
	router := newRouter(files)

	t.Run("contents links to the lecture", func(t *testing.T) {
		page := getLearningPage(t, router, courseURL, "uk")
		if !strings.Contains(page, `href="`+theoryURL+`"`) {
			t.Errorf("course contents should link to the lecture at %s", theoryURL)
		}
	})

	t.Run("lecture renders Markdown and offers practice", func(t *testing.T) {
		page := getLearningPage(t, router, theoryURL, "uk")
		for _, want := range []string{`<html lang="en">`, "Identifying business assets", "<strong>asset</strong>",
			`<h3 class="t-account">Sample account</h3>`,
			"<th>Assets</th>", "<th>Liabilities</th>", "<td>Desk</td>", "<td>Supplier bill</td>"} {
			if !strings.Contains(page, want) {
				t.Errorf("lecture should contain %q", want)
			}
		}
		link := regexp.MustCompile(`<a\b[^>]*\bhref="` + regexp.QuoteMeta(practiceURL) + `"[^>]*>\s*Go to practice\s*</a>`)
		if !link.MatchString(page) {
			t.Errorf("lecture should offer a Go to practice link to %s", practiceURL)
		}
	})

	t.Run("practice shows the matching task in the course language", func(t *testing.T) {
		page := getLearningPage(t, router, practiceURL, "uk")
		if !strings.Contains(page, `<html lang="en">`) || !strings.Contains(page, "Which item is an asset?") {
			t.Error("practice should show the English task linked by lesson_id")
		}
		if strings.Contains(page, "Ownership of the desk makes it a resource of the business.") {
			t.Error("practice should withhold the solution before an attempt")
		}
	})
}
