package content

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed de/*/*.md ua/*/*.md
var materials embed.FS

// Library reads lesson materials from a filesystem rooted at the content directory.
type Library struct {
	files         fs.FS
	includeDrafts bool
}

func NewLibrary(files fs.FS, includeDrafts bool) Library {
	if files == nil {
		files = materials
	}
	return Library{files: files, includeDrafts: includeDrafts}
}

type Lecture struct {
	ID, Title, Body string
}

const (
	TheoryPractice = "practice-theory"
	TAccountCycle  = "t-account-cycle"
)

// Practice describes a localized exercise. Its answer key and solution stay in the library.
type Practice struct {
	ID, Type, Title, Body, Hint string
	Version                     int
	grading                     practiceGrading
	solution                    string
}

type practiceGrading struct {
	CorrectOptions []int            `json:"correct_options"`
	OpeningBalance *tAccountKeyRow  `json:"opening_balance"`
	Entries        []tAccountKeyRow `json:"entries"`
}

type tAccountKeyRow struct {
	Side        string `json:"side"`
	AmountMinor *int64 `json:"amount_minor"`
}

type TAccountKeyEntry struct {
	Side        string
	AmountMinor int64
}

type header struct {
	SchemaVersion int             `json:"schema_version"`
	Type          string          `json:"type"`
	ID            string          `json:"id"`
	Version       int             `json:"version"`
	Jurisdiction  string          `json:"jurisdiction"`
	Locale        string          `json:"locale"`
	Title         string          `json:"title"`
	Status        string          `json:"status"`
	LessonID      string          `json:"lesson_id"`
	Grading       practiceGrading `json:"grading"`
}

func (l Library) Lecture(country, topic, locale string) (Lecture, error) {
	dir, jurisdiction, err := materialDirectory(country, topic, locale)
	if err != nil {
		return Lecture{}, err
	}
	filename := dir + "/lecture-" + topic + "." + locale + ".md"
	meta, body, err := l.read(filename, jurisdiction, locale)
	if err != nil {
		return Lecture{}, err
	}
	if meta.Type != "lecture" {
		return Lecture{}, fmt.Errorf("%s: expected a lecture", filename)
	}
	return Lecture{ID: meta.ID, Title: meta.Title, Body: body}, nil
}

func (l Library) Practices(country, topic, locale, lessonID string) ([]Practice, error) {
	dir, jurisdiction, err := materialDirectory(country, topic, locale)
	if err != nil {
		return nil, err
	}
	files, err := fs.ReadDir(l.files, dir)
	if err != nil {
		return nil, err
	}

	var practices []Practice
	prefix, suffix := "practice-"+topic, "."+locale+".md"
	for _, file := range files {
		name := file.Name()
		if file.IsDir() || !strings.HasSuffix(name, suffix) {
			continue
		}
		stem := strings.TrimSuffix(name, suffix)
		if stem != prefix && !strings.HasPrefix(stem, prefix+"-") {
			continue
		}
		filename := dir + "/" + name
		meta, body, err := l.read(filename, jurisdiction, locale)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if meta.LessonID != lessonID {
			continue
		}
		switch meta.Type {
		case TheoryPractice, "posting", "balance-change", "linked-postings", TAccountCycle, "calculation", "source-document-posting":
		default:
			return nil, fmt.Errorf("%s: unknown practice type %q", filename, meta.Type)
		}
		prompt, hint, solution, found := practiceParts(body)
		if !found || strings.TrimSpace(prompt) == "" {
			return nil, fmt.Errorf("%s: expected a prompt and a separate solution section", filename)
		}
		practices = append(practices, Practice{
			ID: meta.ID, Type: meta.Type, Version: meta.Version,
			Title: meta.Title, Body: prompt, Hint: hint,
			grading: meta.Grading, solution: solution,
		})
	}
	return practices, nil
}

// TheoryAssessment finds the shared answer key for the submitted exercise version
// and the solution in the learner's language.
func (l Library) TheoryAssessment(country, topic, lessonID string, locales []string, exercise Practice) (correctOptions []int, solution string, err error) {
	key, err := l.sharedPracticeKey(country, topic, lessonID, locales, exercise, func(variant Practice) bool {
		return variant.grading.CorrectOptions != nil
	})
	if err != nil {
		return nil, "", err
	}
	if key.ID == "" || exercise.solution == "" {
		return nil, "", fmt.Errorf("incomplete assessment for exercise %q version %d", exercise.ID, exercise.Version)
	}
	return key.grading.CorrectOptions, exercise.solution, nil
}

// TAccountAssessment returns the shared opening balance and transaction key,
// followed by the solution in the learner's language. Unkeyed material can still show totals.
func (l Library) TAccountAssessment(country, topic, lessonID string, locales []string, exercise Practice) ([]TAccountKeyEntry, string, error) {
	key, err := l.sharedPracticeKey(country, topic, lessonID, locales, exercise, func(variant Practice) bool {
		return variant.grading.OpeningBalance != nil || variant.grading.Entries != nil
	})
	if err != nil || key.ID == "" {
		return nil, "", err
	}
	grading := key.grading
	if grading.OpeningBalance == nil || len(grading.Entries) == 0 || exercise.solution == "" {
		return nil, "", fmt.Errorf("incomplete assessment for exercise %q version %d", exercise.ID, exercise.Version)
	}
	rows := make([]TAccountKeyEntry, 0, len(grading.Entries)+1)
	for i, row := range append([]tAccountKeyRow{*grading.OpeningBalance}, grading.Entries...) {
		if row.AmountMinor == nil {
			return nil, "", fmt.Errorf("missing amount at row %d in exercise %q", i+1, exercise.ID)
		}
		rows = append(rows, TAccountKeyEntry{Side: row.Side, AmountMinor: *row.AmountMinor})
	}
	return rows, exercise.solution, nil
}

func (l Library) sharedPracticeKey(country, topic, lessonID string, locales []string, exercise Practice, hasKey func(Practice) bool) (Practice, error) {
	var key Practice
	for _, locale := range locales {
		variants, err := l.Practices(country, topic, locale, lessonID)
		if err != nil {
			return Practice{}, err
		}
		for _, variant := range variants {
			if variant.Type != exercise.Type || variant.ID != exercise.ID || variant.Version != exercise.Version || !hasKey(variant) {
				continue
			}
			if key.ID != "" {
				return Practice{}, fmt.Errorf("multiple answer keys for exercise %q version %d", exercise.ID, exercise.Version)
			}
			key = variant
		}
	}
	return key, nil
}

func (l Library) read(filename, jurisdiction, locale string) (header, string, error) {
	data, err := fs.ReadFile(l.files, filename)
	if err != nil {
		return header{}, "", err
	}
	var meta header
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&meta); err != nil {
		return header{}, "", fmt.Errorf("%s: read metadata: %w", filename, err)
	}
	if meta.Status != "published" && !(l.includeDrafts && meta.Status == "draft") {
		return header{}, "", fs.ErrNotExist
	}
	body := strings.TrimSpace(string(data[decoder.InputOffset():]))
	if meta.SchemaVersion != 1 || meta.Version < 1 || strings.TrimSpace(meta.ID) == "" ||
		strings.TrimSpace(meta.Title) == "" || meta.Jurisdiction != jurisdiction || meta.Locale != locale || body == "" {
		return header{}, "", fmt.Errorf("%s: invalid material metadata or body", filename)
	}
	return meta, body, nil
}

func materialDirectory(country, topic, locale string) (dir, jurisdiction string, err error) {
	if !validSegment(topic) || !validSegment(locale) {
		return "", "", fs.ErrNotExist
	}
	switch country {
	case "de":
		return country + "/" + topic, "deutschland", nil
	case "ua":
		return country + "/" + topic, "ukraine", nil
	}
	return "", "", fs.ErrNotExist
}

func validSegment(segment string) bool {
	return segment != "." && fs.ValidPath(segment) && !strings.ContainsAny(segment, "/\\:")
}

func practiceParts(body string) (prompt, hint, solution string, found bool) {
	var question, help strings.Builder
	part := &question
	remaining := body
	for line := range strings.Lines(body) {
		remaining = remaining[len(line):]
		switch strings.TrimSpace(line) {
		case "<!-- hint -->":
			part = &help
		case "<!-- solution -->":
			return strings.TrimSpace(question.String()), strings.TrimSpace(help.String()), strings.TrimSpace(remaining), true
		default:
			part.WriteString(line)
		}
	}
	return "", "", "", false
}
