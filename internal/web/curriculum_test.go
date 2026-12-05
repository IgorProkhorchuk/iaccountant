package web

import (
	"encoding/xml"
	"reflect"
	"strings"
	"testing"
)

func TestCourseContentsUseTheSameBookBasedCurriculumForBothCountries(t *testing.T) {
	tests := []struct {
		locale, first, last string
	}{
		{"uk", "Для чого бізнесу облік і як його організувати", "Від документів періоду до річної звітності"},
		{"de", "Wozu Betriebe Buchführung brauchen und wie sie beginnen", "Von den Belegen des Jahres zum Abschluss"},
		{"en", "Why businesses keep accounts and how to get started", "From the period’s documents to annual reporting"},
	}

	for _, tt := range tests {
		t.Run(tt.locale, func(t *testing.T) {
			ukrainian := getCurriculum(t, "/"+tt.locale+"/courses/ukrainian-accounting")
			if len(ukrainian) != 21 {
				t.Fatalf("got %d curriculum sections, want 21", len(ukrainian))
			}
			if first, last := ukrainian[0].title, ukrainian[len(ukrainian)-1].title; first != tt.first || last != tt.last {
				t.Errorf("unexpected curriculum sequence from %q to %q", first, last)
			}
			var topicCount int
			for _, section := range ukrainian {
				topicCount += len(section.topics)
				if section.title == "" || len(section.topics) == 0 {
					t.Errorf("expected a title and topics for every section")
				}
			}
			if topicCount != 106 {
				t.Errorf("got %d curriculum topics, want 106", topicCount)
			}
			if tt.locale != "en" {
				german := getCurriculum(t, "/"+tt.locale+"/courses/german-accounting")
				if !reflect.DeepEqual(german, ukrainian) {
					t.Error("both courses should show the same section titles, topics, and order")
				}
			}
		})
	}
}

type curriculumItem struct {
	title  string
	topics []string
}

func getCurriculum(t *testing.T, path string) []curriculumItem {
	t.Helper()
	page := getLearningPage(t, NewRouter(), path, "")
	const listStart = `<ol class="learning-options section-list">`
	_, afterStart, hasList := strings.Cut(page, listStart)
	listBody, _, hasListEnd := strings.Cut(afterStart, "</ol>")
	if !hasList || !hasListEnd || strings.Contains(afterStart, listStart) {
		t.Fatal("expected one continuous list of course sections")
	}
	if strings.Contains(listBody, "<details") {
		t.Error("topics should be visible without expanding a control")
	}
	if strings.Count(listBody, `href="`+path+`/sections/`) != 3 {
		t.Error("expected direct links to the three available theory pages")
	}

	var list struct {
		Sections []struct {
			Heading struct {
				Text string `xml:",chardata"`
				Link struct {
					Text string `xml:",chardata"`
				} `xml:"a"`
			} `xml:"h2"`
			Topics []string `xml:"ul>li"`
		} `xml:"li"`
	}
	if err := xml.Unmarshal([]byte(listStart+listBody+"</ol>"), &list); err != nil {
		t.Fatalf("parse the course outline: %v", err)
	}
	outline := make([]curriculumItem, 0, len(list.Sections))
	for _, section := range list.Sections {
		outline = append(outline, curriculumItem{
			title:  strings.TrimSpace(section.Heading.Text + section.Heading.Link.Text),
			topics: section.Topics,
		})
	}
	return outline
}
