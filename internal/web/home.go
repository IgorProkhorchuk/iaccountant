package web

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

func renderHome(w http.ResponseWriter, r *http.Request) {
	locale := r.PathValue("locale")
	if !supportsHomeLanguage(locale) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Language", locale)
	templ.Handler(homePage(locale, homeText(locale))).ServeHTTP(w, r)
}

func preferredHomeLanguage(r *http.Request) string {
	browserLanguages := strings.Join(r.Header.Values("Accept-Language"), ",")
	selected := "uk"
	var highestWeight float64
	for preference := range strings.SplitSeq(browserLanguages, ",") {
		tag, parameter, weighted := strings.Cut(preference, ";")
		lang, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
		if !supportsHomeLanguage(lang) {
			continue
		}

		weight := 1.0
		if weighted {
			key, value, _ := strings.Cut(parameter, "=")
			if !strings.EqualFold(strings.TrimSpace(key), "q") {
				continue
			}
			var err error
			weight, err = strconv.ParseFloat(strings.TrimSpace(value), 64)
			if err != nil {
				continue
			}
		}
		if weight > highestWeight && weight <= 1 {
			selected, highestWeight = lang, weight
		}
	}
	return selected
}

func supportsHomeLanguage(tag string) bool {
	for _, language := range homeLanguages() {
		if tag == language.tag {
			return true
		}
	}
	return false
}
