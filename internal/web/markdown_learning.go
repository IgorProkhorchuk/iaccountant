package web

import (
	"bytes"
	"errors"
	"io/fs"
	"net/http"
	"slices"
	"strconv"

	"github.com/a-h/templ"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"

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

	submitted := -1
	if r.Method == http.MethodPost {
		w.Header().Set("Cache-Control", "no-store")
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := r.ParseForm(); err != nil {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		ids, versions := r.PostForm["exercise_id"], r.PostForm["version"]
		if len(ids) == 1 && len(versions) == 1 {
			submitted = slices.IndexFunc(practices, func(p content.Practice) bool {
				return (p.Type == content.TheoryPractice || p.Type == content.TAccountCycle) &&
					p.ID == ids[0] && strconv.Itoa(p.Version) == versions[0]
			})
		}
		if submitted < 0 {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
	}

	theoryLabels := theoryText(locale)
	exercises := make([]practiceView, 0, len(practices))
	for i, exercise := range practices {
		view := practiceView{title: exercise.Title}
		if exercise.Hint != "" {
			view.hint = markdownComponent(exercise.Hint)
		}
		switch exercise.Type {
		case content.TheoryPractice:
			form, err := newTheoryForm(exercise, i+1)
			if err != nil {
				writeMaterialError(w, r, err)
				return
			}
			if i == submitted {
				key, solution, err := pages.library.TheoryAssessment(course.Jurisdiction, topic, lecture.ID, course.Languages, exercise)
				if err != nil {
					writeMaterialError(w, r, err)
					return
				}
				if err := form.grade(r.PostForm, key, solution, theoryLabels); err != nil {
					writeMaterialError(w, r, err)
					return
				}
			}
			view.theory = &form
		case content.TAccountCycle:
			form, err := newTAccountForm(exercise, locale, i+1)
			if err != nil {
				writeMaterialError(w, r, err)
				return
			}
			if i == submitted {
				if answer := form.summarize(r.PostForm); answer != nil {
					key, solution, err := pages.library.TAccountAssessment(course.Jurisdiction, topic, lecture.ID, course.Languages, exercise)
					if err == nil && key != nil {
						err = form.grade(key, answer, solution, theoryLabels)
					}
					if err != nil {
						writeMaterialError(w, r, err)
						return
					}
				}
			}
			view.body = markdownComponent(exercise.Body)
			view.tAccount = &form
		default:
			view.body = markdownComponent(exercise.Body)
		}
		exercises = append(exercises, view)
	}
	labels := learningText(locale)
	serveLearningPage(w, r, locale, labels.openPractice+" · "+lecture.Title,
		learningLink{title: lecture.Title, href: sectionPath(locale, course.Slug, topic)},
		pages.markdownLanguagePath(course, topic, true),
		learningPractice(lecture.Title, labels.hint, theoryLabels, exercises))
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
	theory     *theoryFormView
	tAccount   *tAccountFormView
}

func markdownComponent(markdown string) templ.Component {
	var html bytes.Buffer
	err := goldmark.New(
		goldmark.WithExtensions(extension.Table),
		goldmark.WithParserOptions(parser.WithAttribute()),
	).Convert([]byte(markdown), &html)
	return templ.Raw(html.String(), err)
}
