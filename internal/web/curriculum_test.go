package web

import (
	"encoding/xml"
	"reflect"
	"strings"
	"testing"
)

func TestCourseContentsFollowTheSameLearningSequence(t *testing.T) {
	sectionIDs := strings.Fields(`
		why-accounting assets-and-balance-sheet inventory-count balance-sheet-to-accounts
		double-entry documents-and-records income-expenses-and-profit basic-accounting-cycle
		purchases-and-sales vat settlements-and-adjustments owner-transactions payroll taxes-and-expenses
		non-current-assets depreciation-and-impairment current-assets equity-liabilities-and-provisions
		period-adjustments imports-and-exports annual-financial-statements complete-practice
	`)
	tests := []struct {
		locale, first, last string
		levels              [3]string
	}{
		{"uk", "Навіщо потрібен бухгалтерський облік", "Наскрізна практика: від документів до звітності", [3]string{"Рівень 1", "Рівень 2", "Рівень 3"}},
		{"de", "Wozu braucht ein Unternehmen Buchführung?", "Praxisfall: von den Belegen bis zum Abschluss", [3]string{"Stufe 1", "Stufe 2", "Stufe 3"}},
		{"en", "Why businesses need accounting", "End-to-end practice: from documents to financial statements", [3]string{"Level 1", "Level 2", "Level 3"}},
	}

	for _, tt := range tests {
		t.Run(tt.locale, func(t *testing.T) {
			ukrainian := getCurriculum(t, "/"+tt.locale+"/courses/ukrainian-accounting")
			if len(ukrainian) != len(sectionIDs) {
				t.Fatalf("got %d curriculum sections, want %d", len(ukrainian), len(sectionIDs))
			}
			if first, last := ukrainian[0].title(), ukrainian[len(ukrainian)-1].title(); first != tt.first || last != tt.last {
				t.Errorf("unexpected curriculum sequence from %q to %q", first, last)
			}

			seen := make(map[string]string, len(ukrainian))
			for i, section := range ukrainian {
				if want := sectionIDs[i]; section.ID != want {
					t.Errorf("section %d = %q, want %q", i+1, section.ID, want)
				}
				level := tt.levels[0]
				switch {
				case i >= 14:
					level = tt.levels[2]
				case i >= 8:
					level = tt.levels[1]
				}
				if section.level() != level || section.title() == "" || section.goal() == "" || len(section.Topics) < 3 {
					t.Errorf("section %q should have a title, learning goal, at least three topics and level %q", section.ID, level)
				}
				prerequisites := section.detail("outline-prerequisites").Links
				if (i == 0) != (len(prerequisites) == 0) {
					t.Errorf("only the first section should have no prerequisites, got %q with %v", section.ID, prerequisites)
				}
				for _, link := range prerequisites {
					id, fragment := strings.CutPrefix(link.Href, "#")
					title, earlier := seen[id]
					if !fragment || !earlier || strings.TrimSpace(link.Text) != title {
						t.Errorf("section %q has an invalid prerequisite link %+v", section.ID, link)
					}
				}
				seen[section.ID] = section.title()
			}

			if tt.locale == "en" {
				return
			}
			german := getCurriculum(t, "/"+tt.locale+"/courses/german-accounting")
			if len(german) != len(ukrainian) {
				t.Fatalf("German course has %d sections, Ukrainian course has %d", len(german), len(ukrainian))
			}
			for i, de := range german {
				ua := ukrainian[i]
				if de.ID != ua.ID || de.title() != ua.title() || de.goal() != ua.goal() ||
					de.level() != ua.level() || !reflect.DeepEqual(de.detail("outline-prerequisites"), ua.detail("outline-prerequisites")) ||
					len(de.Topics) < 3 || len(ua.Topics) < 3 || !reflect.DeepEqual(de.Topics[:3], ua.Topics[:3]) {
					t.Errorf("section %d should share its title, goal, level, prerequisites and core topics across courses", i+1)
				}
			}
		})
	}
}

func TestCourseContentsShowLocalAccountingTopicsForTheSelectedCountry(t *testing.T) {
	tests := []struct {
		path, local, other string
	}{
		{"/uk/courses/ukrainian-accounting", "військовий збір", "Lohnsteuer"},
		{"/de/courses/ukrainian-accounting", "Militärabgabe", "Lohnsteuer"},
		{"/en/courses/ukrainian-accounting", "military levy", "Lohnsteuer"},
		{"/uk/courses/german-accounting", "Lohnsteuer", "військовий збір"},
		{"/de/courses/german-accounting", "Lohnsteuer", "Militärabgabe"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			for _, section := range getCurriculum(t, tt.path) {
				if section.ID != "payroll" {
					continue
				}
				topics := strings.Join(section.Topics, "\n")
				if !strings.Contains(topics, tt.local) || strings.Contains(topics, tt.other) {
					t.Errorf("payroll topics should include %q and omit %q, got %v", tt.local, tt.other, section.Topics)
				}
				return
			}
			t.Fatal("expected a payroll section")
		})
	}
}

type curriculumItem struct {
	ID      string `xml:"id,attr"`
	Level   string `xml:"-"`
	Heading struct {
		Text string `xml:",chardata"`
		Link struct {
			Text string `xml:",chardata"`
		} `xml:"a"`
	} `xml:"h3"`
	Details []curriculumDetail `xml:"p"`
	Topics  []string           `xml:"ul>li"`
}

type curriculumDetail struct {
	Class string `xml:"class,attr"`
	Text  string `xml:",chardata"`
	Links []struct {
		Href string `xml:"href,attr"`
		Text string `xml:",chardata"`
	} `xml:"a"`
}

func (item curriculumItem) title() string {
	return strings.TrimSpace(item.Heading.Text + item.Heading.Link.Text)
}

func (item curriculumItem) goal() string {
	return strings.TrimSpace(item.detail("outline-goal").Text)
}

func (item curriculumItem) level() string {
	return item.Level
}

func (item curriculumItem) detail(class string) curriculumDetail {
	for _, detail := range item.Details {
		if detail.Class == class {
			return detail
		}
	}
	return curriculumDetail{}
}

func getCurriculum(t *testing.T, path string) []curriculumItem {
	t.Helper()
	page := getLearningPage(t, NewRouter(), path, "")
	const contentsStart = `<div class="study-content contents-layout">`
	_, afterStart, hasContents := strings.Cut(page, contentsStart)
	contents, _, hasEnd := strings.Cut(afterStart, "</main>")
	if !hasContents || !hasEnd {
		t.Fatal("expected the course outline in the main content")
	}
	if strings.Contains(contents, "<details") {
		t.Error("topics should be visible without expanding a control")
	}
	if strings.Count(contents, `href="`+path+`/sections/`) != 3 {
		t.Error("expected direct links to the three available theory pages")
	}

	var outline struct {
		Links []struct {
			Href  string   `xml:"href,attr"`
			Spans []string `xml:"span"`
		} `xml:"nav>ul>li>a"`
		Levels []struct {
			ID     string `xml:"id,attr"`
			Label  string `xml:"header>p"`
			Title  string `xml:"header>h2"`
			Topics struct {
				Start    int              `xml:"start,attr"`
				Sections []curriculumItem `xml:"li"`
			} `xml:"ol"`
		} `xml:"div>section"`
	}
	if err := xml.Unmarshal([]byte(contentsStart+contents), &outline); err != nil {
		t.Fatalf("parse the course outline: %v", err)
	}
	if len(outline.Levels) != 3 || len(outline.Links) != len(outline.Levels) {
		t.Fatalf("got %d levels and %d navigation links, want three of each", len(outline.Levels), len(outline.Links))
	}
	var sections []curriculumItem
	for i, level := range outline.Levels {
		link := outline.Links[i]
		label, title := strings.TrimSpace(level.Label), strings.TrimSpace(level.Title)
		if level.ID == "" || title == "" || link.Href != "#"+level.ID ||
			!reflect.DeepEqual(link.Spans, []string{label, title}) {
			t.Errorf("navigation link %+v does not identify level %q (%s)", link, level.ID, title)
		}
		if want := len(sections) + 1; level.Topics.Start != want {
			t.Errorf("numbering for level %q starts at %d, want %d", level.ID, level.Topics.Start, want)
		}
		for _, section := range level.Topics.Sections {
			section.Level = label
			sections = append(sections, section)
		}
	}
	return sections
}
