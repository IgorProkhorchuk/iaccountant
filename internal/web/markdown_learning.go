package web

import (
	"bytes"
	"errors"
	"io/fs"
	"net/http"

	"github.com/a-h/templ"
	"github.com/yuin/goldmark"

	"iaccountant/internal/catalog"
	"iaccountant/internal/content"
)

func (pages learningRoutes) renderMarkdownLecture(w http.ResponseWriter, r *http.Request, course catalog.Course, topic, locale string, lecture content.Lecture) {
	practices, err := pages.library.Practices(course.Jurisdiction, topic, locale, lecture.ID)
	if err != nil {
		writeMaterialError(w, r, err)
		return
	}

	labels := learningText(locale)
	var practice *learningLink
	if len(practices) > 0 {
		practice = &learningLink{title: labels.openPractice, href: practicePath(locale, course.Slug, topic), lang: locale}
	}
	serveLearningPage(w, r, locale, lecture.Title,
		learningLink{title: labels.contents, href: coursePath(locale, course.Slug)},
		pages.markdownLanguagePath(course, topic, false),
		learningTheory(lecture.Title, markdownComponent(lecture.Body), practice))
}

func (pages learningRoutes) renderLessonPractice(w http.ResponseWriter, r *http.Request) {
	locale, topic := r.PathValue("locale"), r.PathValue("sectionSlug")
	course, found := catalog.FindCourse(r.PathValue("courseSlug"))
	if !found || !course.SupportsLanguage(locale) {
		http.NotFound(w, r)
		return
	}
	lecture, err := pages.library.Lecture(course.Jurisdiction, topic, locale)
	if err != nil {
		writeMaterialError(w, r, err)
		return
	}
	practices, err := pages.library.Practices(course.Jurisdiction, topic, locale, lecture.ID)
	if err != nil {
		writeMaterialError(w, r, err)
		return
	}
	if len(practices) == 0 {
		http.NotFound(w, r)
		return
	}

	exercises := make([]practiceView, 0, len(practices))
	for _, practice := range practices {
		exercise := practiceView{title: practice.Title, body: markdownComponent(practice.Body)}
		if practice.Hint != "" {
			exercise.hint = markdownComponent(practice.Hint)
		}
		exercises = append(exercises, exercise)
	}
	labels := learningText(locale)
	serveLearningPage(w, r, locale, labels.openPractice+" · "+lecture.Title,
		learningLink{title: lecture.Title, href: sectionPath(locale, course.Slug, topic)},
		pages.markdownLanguagePath(course, topic, true),
		learningPractice(lecture.Title, labels.hint, exercises))
}

func (pages learningRoutes) markdownLanguagePath(course catalog.Course, topic string, practice bool) func(string) string {
	return func(locale string) string {
		if !course.SupportsLanguage(locale) {
			return ""
		}
		lecture, err := pages.library.Lecture(course.Jurisdiction, topic, locale)
		if err != nil {
			return ""
		}
		if practice {
			exercises, err := pages.library.Practices(course.Jurisdiction, topic, locale, lecture.ID)
			if err != nil || len(exercises) == 0 {
				return ""
			}
			return practicePath(locale, course.Slug, topic)
		}
		return sectionPath(locale, course.Slug, topic)
	}
}

func writeMaterialError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, fs.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

type practiceView struct {
	title      string
	body, hint templ.Component
}

func markdownComponent(markdown string) templ.Component {
	var html bytes.Buffer
	err := goldmark.Convert([]byte(markdown), &html)
	return templ.Raw(html.String(), err)
}
