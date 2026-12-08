package web

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"iaccountant/internal/catalog"
	"iaccountant/internal/content"
)

type learningRoutes struct {
	library content.Library
}

func renderCountrySelection(w http.ResponseWriter, r *http.Request) {
	locale := r.PathValue("locale")
	if !supportsHomeLanguage(locale) {
		http.NotFound(w, r)
		return
	}
	labels := learningText(locale)
	courses := catalog.Courses()
	countries := make([]learningLink, 0, len(courses))
	for _, course := range courses {
		countries = append(countries, learningLink{
			title: labels.countryName(course.Jurisdiction),
			href:  courseEntryPath(locale, course),
			flag:  "flag-" + course.Jurisdiction,
		})
	}
	serveLearningPage(w, r, locale, labels.chooseCountry,
		learningLink{title: labels.home, href: homePath(locale)},
		courseSelectionPath,
		learningChoices(labels.chooseCountry, labels.countryIntro, countries))
}

func (pages learningRoutes) renderCourseContents(w http.ResponseWriter, r *http.Request) {
	locale := r.PathValue("locale")
	course, found := catalog.FindCourse(r.PathValue("courseSlug"))
	if !supportsHomeLanguage(locale) || !found {
		http.NotFound(w, r)
		return
	}
	if !course.SupportsLanguage(locale) {
		redirectPage(w, r, courseEntryPath(locale, course), http.StatusFound)
		return
	}

	sections := catalog.Sections(course.Jurisdiction, locale)
	if len(sections) == 0 {
		http.NotFound(w, r)
		return
	}

	theoryPaths := make(map[string]string, len(sections))
	for _, section := range sections {
		theoryPaths[section.ID] = sectionPath(locale, course.Slug, section.Slug)
	}
	curriculum := catalog.Curriculum(course.Jurisdiction, locale)
	outlineSections := make([]outlineSection, 0, len(curriculum))
	sectionTitles := make(map[string]string, len(curriculum))
	for _, section := range curriculum {
		href := theoryPaths[section.TheoryID]
		_, err := pages.library.Lecture(course.Jurisdiction, section.ID, locale)
		switch {
		case err == nil:
			href = sectionPath(locale, course.Slug, section.ID)
		case !errors.Is(err, fs.ErrNotExist):
			writeMaterialError(w, r, err)
			return
		}
		prerequisites := make([]learningLink, 0, len(section.Prerequisites))
		for _, id := range section.Prerequisites {
			prerequisites = append(prerequisites, learningLink{title: sectionTitles[id], href: "#" + id})
		}
		outlineSections = append(outlineSections, outlineSection{
			CurriculumSection: section,
			theoryHref:        href,
			prerequisites:     prerequisites,
		})
		sectionTitles[section.ID] = section.Title
	}
	labels := learningText(locale)
	title := labels.contents + " · " + labels.countryName(course.Jurisdiction)
	serveLearningPage(w, r, locale, title,
		learningLink{title: labels.countries, href: courseSelectionPath(locale)},
		func(lang string) string { return courseEntryPath(lang, course) },
		learningContents(labels.countryName(course.Jurisdiction), labels, outlineLevels(outlineSections, labels)))
}

func renderCourseLanguages(w http.ResponseWriter, r *http.Request) {
	locale := r.PathValue("locale")
	course, found := catalog.FindCourse(r.PathValue("courseSlug"))
	if !supportsHomeLanguage(locale) || !found {
		http.NotFound(w, r)
		return
	}

	labels := learningText(locale)
	options := make([]learningLink, 0, len(course.Languages))
	names := make([]string, 0, len(course.Languages))
	for _, available := range course.Languages {
		names = append(names, labels.languageNames[available])
		for _, language := range homeLanguages() {
			if language.tag == available {
				options = append(options, learningLink{
					title: language.name,
					href:  coursePath(available, course.Slug),
					lang:  available,
				})
				break
			}
		}
	}
	languageList := names[0]
	if len(names) > 1 {
		last := len(names) - 1
		languageList = strings.Join(names[:last], ", ") + labels.languageAnd + names[last]
	}
	title := labels.chooseLanguage + " · " + labels.countryName(course.Jurisdiction)
	intro := fmt.Sprintf(labels.availableLanguages, languageList)
	serveLearningPage(w, r, locale, title,
		learningLink{title: labels.countries, href: courseSelectionPath(locale)},
		func(lang string) string { return courseLanguagePath(lang, course.Slug) },
		learningChoices(title, intro, options))
}

type outlineSection struct {
	catalog.CurriculumSection
	theoryHref    string
	prerequisites []learningLink
}

type outlineLevel struct {
	id, label, name string
	start           int
	sections        []outlineSection
}

func outlineLevels(sections []outlineSection, labels learningLabels) []outlineLevel {
	levels := make([]outlineLevel, len(labels.levelNames))
	for i, name := range labels.levelNames {
		number := strconv.Itoa(i + 1)
		levels[i] = outlineLevel{id: "level-" + number, label: labels.level + " " + number, name: name}
	}
	for i, section := range sections {
		level := &levels[section.Level-1]
		if len(level.sections) == 0 {
			level.start = i + 1
		}
		level.sections = append(level.sections, section)
	}
	return levels
}

func (pages learningRoutes) renderCourseSection(w http.ResponseWriter, r *http.Request) {
	locale := r.PathValue("locale")
	course, found := catalog.FindCourse(r.PathValue("courseSlug"))
	if !found || !course.SupportsLanguage(locale) {
		http.NotFound(w, r)
		return
	}
	sectionSlug := r.PathValue("sectionSlug")
	lecture, err := pages.library.Lecture(course.Jurisdiction, sectionSlug, locale)
	switch {
	case err == nil:
		pages.renderMarkdownLecture(w, r, course, sectionSlug, locale, lecture)
		return
	case !errors.Is(err, fs.ErrNotExist):
		writeMaterialError(w, r, err)
		return
	}
	for _, section := range catalog.Sections(course.Jurisdiction, locale) {
		if section.Slug != sectionSlug {
			continue
		}
		labels := learningText(locale)
		var practice *learningLink
		if course.Jurisdiction == "de" && section.ID == "b" {
			practice = &learningLink{title: labels.practice, href: bankLoanExercisePath, lang: "uk"}
		}
		serveLearningPage(w, r, locale, section.Title,
			learningLink{title: labels.contents, href: coursePath(locale, course.Slug)},
			func(lang string) string {
				if !course.SupportsLanguage(lang) {
					return ""
				}
				return sectionPath(lang, course.Slug, section.Slug)
			},
			learningTheory(section.Title, theoryParagraphs(section.Theory), practice))
		return
	}
	http.NotFound(w, r)
}

func serveLearningPage(w http.ResponseWriter, r *http.Request, lang, title string, back learningLink, pathForLocale func(string) string, content templ.Component) {
	w.Header().Set("Content-Language", lang)
	templ.Handler(learningPage(lang, title, back, pageLanguageMenu(lang, pathForLocale), content)).ServeHTTP(w, r)
}

type learningLabels struct {
	chooseCountry, countryIntro         string
	germany, ukraine                    string
	home, countries, contents, practice string
	openPractice, hint                  string
	chooseLanguage, availableLanguages  string
	level, prerequisites                string
	levels                              string
	levelNames                          [3]string
	languageAnd                         string
	languageNames                       map[string]string
}

func (l learningLabels) countryName(jurisdiction string) string {
	if jurisdiction == "ua" {
		return l.ukraine
	}
	return l.germany
}

func learningText(lang string) learningLabels {
	switch lang {
	case "de":
		return learningLabels{
			chooseCountry:      "Nach den Regeln welches Landes möchtest du lernen?",
			countryIntro:       "Deine Wahl bestimmt, welche Konten, Belege und Buchführungsregeln der Kurs verwendet.",
			germany:            "Deutschland",
			ukraine:            "Ukraine",
			home:               "Startseite",
			countries:          "Zur Länderauswahl",
			contents:           "Kursübersicht",
			practice:           "Übung zu Soll und Haben (auf Ukrainisch)",
			openPractice:       "Zur Übung",
			hint:               "Hinweis",
			chooseLanguage:     "Kurssprache wählen",
			availableLanguages: "Dieser Kurs ist auf %s verfügbar.",
			level:              "Stufe",
			prerequisites:      "Voraussetzungen",
			levels:             "Kursstufen",
			levelNames:         [3]string{"Grundlagen der Buchführung", "Typische Geschäftsvorfälle", "Bewertung und Abschluss"},
			languageAnd:        " und ",
			languageNames:      map[string]string{"de": "Deutsch", "uk": "Ukrainisch", "en": "Englisch"},
		}
	case "en":
		return learningLabels{
			chooseCountry:      "Choose which country’s accounting rules to study",
			countryIntro:       "Your choice determines which accounts, documents and accounting rules the course uses.",
			germany:            "Germany",
			ukraine:            "Ukraine",
			home:               "Home",
			countries:          "Back to country selection",
			contents:           "Course contents",
			openPractice:       "Go to practice",
			hint:               "Hint",
			chooseLanguage:     "Choose a course language",
			availableLanguages: "This course is available in %s.",
			level:              "Level",
			prerequisites:      "Prerequisites",
			levels:             "Course levels",
			levelNames:         [3]string{"Accounting fundamentals", "Common transactions", "Valuation and reporting"},
			languageAnd:        " and ",
			languageNames:      map[string]string{"de": "German", "uk": "Ukrainian", "en": "English"},
		}
	default:
		return learningLabels{
			chooseCountry:      "За правилами якої країни навчатися?",
			countryIntro:       "Вибір визначає, які рахунки, документи й облікові правила використовує курс.",
			germany:            "Німеччина",
			ukraine:            "Україна",
			home:               "Головна",
			countries:          "До вибору країни",
			contents:           "Зміст курсу",
			practice:           "Вправа на дебет і кредит",
			openPractice:       "Перейти до практики",
			hint:               "Підказка",
			chooseLanguage:     "Обери мову курсу",
			availableLanguages: "Цей курс доступний %s.",
			level:              "Рівень",
			prerequisites:      "Передумови",
			levels:             "Рівні курсу",
			levelNames:         [3]string{"Основи обліку", "Типові операції", "Оцінка і звітність"},
			languageAnd:        " та ",
			languageNames:      map[string]string{"de": "німецькою", "uk": "українською", "en": "англійською"},
		}
	}
}
