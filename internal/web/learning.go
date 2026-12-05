package web

import (
	"net/http"

	"github.com/a-h/templ"

	"iaccountant/internal/catalog"
)

func renderCountrySelection(w http.ResponseWriter, r *http.Request) {
	lang := requestPageLanguage(r)
	labels := learningText(lang)
	countries := []learningLink{
		{title: labels.germany, href: "/de/" + lang, flag: "flag-de"},
		{title: labels.ukraine, href: "/ua/" + lang, flag: "flag-ua"},
	}
	w.Header().Add("Vary", "Accept-Language")
	serveLearningPage(w, r, lang, labels.chooseCountry,
		learningLink{title: labels.home, href: "/?lang=" + lang},
		learningChoices(labels.chooseCountry, labels.countryIntro, countries))
}

func renderCourseContents(w http.ResponseWriter, r *http.Request) {
	country, lang := r.PathValue("country"), r.PathValue("lang")
	labels := learningText(lang)
	back := learningLink{title: labels.countries, href: "/learn?lang=" + lang}

	if country == "de" && lang == "en" {
		const title = "Choose a language for the German course"
		const intro = "This course is available in German and Ukrainian. Choose a language to see its contents."
		languages := []learningLink{
			{title: "Deutsch", href: "/de/de", lang: "de"},
			{title: "Українська", href: "/de/uk", lang: "uk"},
		}
		serveLearningPage(w, r, lang, title, back, learningChoices(title, intro, languages))
		return
	}

	sections := catalog.Sections(country, lang)
	if len(sections) == 0 {
		http.NotFound(w, r)
		return
	}

	basePath := "/" + country + "/" + lang
	planned := catalog.PlannedSections(country, lang)
	outlineSections := make([]outlineSection, 0, len(sections)+len(planned))
	for _, section := range sections {
		outlineSections = append(outlineSections, outlineSection{
			title:  section.Title,
			href:   basePath + "/sections/" + section.ID,
			topics: section.Topics,
		})
	}
	for _, section := range planned {
		outlineSections = append(outlineSections, outlineSection{title: section.Title, topics: section.Topics})
	}
	countryName := labels.germany
	if country == "ua" {
		countryName = labels.ukraine
	}
	title := labels.contents + " · " + countryName
	serveLearningPage(w, r, lang, title, back, learningContents(title, labels.chooseSection, outlineSections))
}

type outlineSection struct {
	title, href string
	topics      []string
}

func renderCourseSection(w http.ResponseWriter, r *http.Request) {
	country, lang := r.PathValue("country"), r.PathValue("lang")
	sectionID := r.PathValue("section")
	for _, section := range catalog.Sections(country, lang) {
		if section.ID != sectionID {
			continue
		}
		labels := learningText(lang)
		var practice *learningLink
		if country == "de" && section.ID == "b" {
			practice = &learningLink{title: labels.practice, href: lessonPath, lang: "uk"}
		}
		serveLearningPage(w, r, lang, section.Title,
			learningLink{title: labels.contents, href: "/" + country + "/" + lang},
			learningTheory(section.Title, section.Theory, practice))
		return
	}
	http.NotFound(w, r)
}

func serveLearningPage(w http.ResponseWriter, r *http.Request, lang, title string, back learningLink, content templ.Component) {
	w.Header().Set("Content-Language", lang)
	templ.Handler(learningPage(lang, title, back, content)).ServeHTTP(w, r)
}

type learningLabels struct {
	chooseCountry, countryIntro, chooseSection string
	germany, ukraine                           string
	home, countries, contents, practice        string
}

func learningText(lang string) learningLabels {
	switch lang {
	case "de":
		return learningLabels{
			chooseCountry: "Nach den Regeln welches Landes möchtest du lernen?",
			countryIntro:  "Deine Wahl bestimmt, welche Konten, Belege und Buchführungsregeln der Kurs verwendet.",
			chooseSection: "Sieh dir die Themen an und öffne die verfügbaren Theorieabschnitte.",
			germany:       "Deutschland",
			ukraine:       "Ukraine",
			home:          "Startseite",
			countries:     "Zur Länderauswahl",
			contents:      "Kursübersicht",
			practice:      "Übung zu Soll und Haben (auf Ukrainisch)",
		}
	case "en":
		return learningLabels{
			chooseCountry: "Choose which country’s accounting rules to study",
			countryIntro:  "Your choice determines which accounts, documents and accounting rules the course uses.",
			chooseSection: "Browse the topics and open the available theory sections.",
			germany:       "Germany",
			ukraine:       "Ukraine",
			home:          "Home",
			countries:     "Back to country selection",
			contents:      "Course contents",
		}
	default:
		return learningLabels{
			chooseCountry: "За правилами якої країни навчатися?",
			countryIntro:  "Вибір визначає, які рахунки, документи й облікові правила використовує курс.",
			chooseSection: "Переглянь теми курсу й відкрий доступну теорію.",
			germany:       "Німеччина",
			ukraine:       "Україна",
			home:          "Головна",
			countries:     "До вибору країни",
			contents:      "Зміст курсу",
			practice:      "Вправа на дебет і кредит",
		}
	}
}
