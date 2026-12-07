package content_test

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"iaccountant/internal/catalog"
)

func TestLectureFilesFollowContentStandard(t *testing.T) {
	sectionHeadings := map[string][]string{
		"de": {"Lernziel", "Erklärung", "Beispiel", "Zusammenfassung"},
		"en": {"Learning objective", "Explanation", "Example", "Summary"},
		"uk": {"Навчальна ціль", "Пояснення", "Приклад", "Підсумок"},
	}
	courseSlugs := map[string]string{
		"deutschland": "german-accounting",
		"ukraine":     "ukrainian-accounting",
	}
	statuses := []string{"draft", "in_review", "approved", "published", "archived", "suspended"}

	content := os.DirFS(".")
	lectureCount := 0
	err := fs.WalkDir(content, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || entry.Name() == "README.md" || path.Ext(name) != ".md" {
			return nil
		}
		document, err := fs.ReadFile(content, name)
		if err != nil {
			return err
		}

		var header struct {
			SchemaVersion int    `json:"schema_version"`
			Type          string `json:"type"`
			ID            string `json:"id"`
			Version       int    `json:"version"`
			Jurisdiction  string `json:"jurisdiction"`
			Locale        string `json:"locale"`
			Title         string `json:"title"`
			Status        string `json:"status"`
		}
		decoder := json.NewDecoder(bytes.NewReader(document))
		if err := decoder.Decode(&header); err != nil {
			t.Errorf("%s: expected a JSON header: %v", name, err)
			return nil
		}
		if header.Type != "lecture" && !strings.HasPrefix(entry.Name(), "lecture-") {
			return nil
		}
		lectureCount++

		t.Run(name, func(t *testing.T) {
			if header.SchemaVersion != 1 || header.Type != "lecture" || header.Version < 1 ||
				strings.TrimSpace(header.ID) == "" || strings.TrimSpace(header.Title) == "" {
				t.Error("expected a schema version 1 lecture with an ID, title and positive version")
			}
			if !slices.Contains(statuses, header.Status) {
				t.Errorf("unknown editorial status %q", header.Status)
			}
			course, found := catalog.FindCourse(courseSlugs[header.Jurisdiction])
			if !found || !course.SupportsLanguage(header.Locale) {
				t.Errorf("locale %q is unavailable for jurisdiction %q", header.Locale, header.Jurisdiction)
			}
			wantName := "lecture-" + path.Base(path.Dir(name)) + "." + header.Locale + ".md"
			if entry.Name() != wantName {
				t.Errorf("filename = %q, want %q", entry.Name(), wantName)
			}

			body := strings.ReplaceAll(string(document[decoder.InputOffset():]), "\r\n", "\n")
			if !utf8.Valid(document) || document[0] != '{' || !strings.HasPrefix(body, "\n\n") {
				t.Error("expected a UTF-8 file starting with a JSON header followed by a blank line")
			}
			checkLectureSections(t, body, sectionHeadings[header.Locale])
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if lectureCount == 0 {
		t.Fatal("expected to find lectures in the content directory")
	}
}

func checkLectureSections(t *testing.T, body string, headings []string) {
	t.Helper()
	markdown := "\n" + strings.TrimSpace(body) + "\n"
	remaining := markdown
	for _, heading := range headings {
		marker := "\n## " + heading + "\n"
		_, after, found := strings.Cut(remaining, marker)
		if !found || strings.Count(markdown, marker) != 1 {
			t.Errorf("expected exactly one section %q in the standard order", heading)
			continue
		}
		section, _, _ := strings.Cut("\n"+after, "\n## ")
		if strings.TrimSpace(section) == "" {
			t.Errorf("section %q has no content", heading)
		}
		remaining = "\n" + after
	}
}
