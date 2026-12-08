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

// Practice contains the material a learner can see before submitting an answer.
type Practice struct {
	Title, Body, Hint string
}

type header struct {
	SchemaVersion int    `json:"schema_version"`
	Type          string `json:"type"`
	ID            string `json:"id"`
	Version       int    `json:"version"`
	Jurisdiction  string `json:"jurisdiction"`
	Locale        string `json:"locale"`
	Title         string `json:"title"`
	Status        string `json:"status"`
	LessonID      string `json:"lesson_id"`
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
		case "practice-theory", "posting", "balance-change", "linked-postings", "t-account-cycle", "calculation", "source-document-posting":
			// All practice types use the same Markdown presentation before submission.
		default:
			return nil, fmt.Errorf("%s: unknown practice type %q", filename, meta.Type)
		}
		prompt, hint, found := practicePrompt(body)
		if !found || strings.TrimSpace(prompt) == "" {
			return nil, fmt.Errorf("%s: expected a prompt and a separate solution section", filename)
		}
		practices = append(practices, Practice{Title: meta.Title, Body: prompt, Hint: hint})
	}
	return practices, nil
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

func practicePrompt(body string) (prompt, hint string, found bool) {
	var question, help strings.Builder
	part := &question
	for line := range strings.Lines(body) {
		switch strings.TrimSpace(line) {
		case "<!-- hint -->":
			part = &help
		case "<!-- solution -->":
			return strings.TrimSpace(question.String()), strings.TrimSpace(help.String()), true
		default:
			part.WriteString(line)
		}
	}
	return "", "", false
}
