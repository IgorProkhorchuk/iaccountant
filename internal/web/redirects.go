package web

import (
	"net/http"

	"iaccountant/internal/catalog"
)

func registerLegacyRedirects(mux *http.ServeMux) {
	mux.HandleFunc("GET /learn", redirectEntry(courseSelectionPath))
	for _, course := range catalog.Courses() {
		for _, language := range homeLanguages() {
			locale := language.tag
			legacyCourse := "/" + course.Jurisdiction + "/" + locale
			mux.HandleFunc("GET "+legacyCourse, permanentRedirect(courseEntryPath(locale, course)))
			for _, section := range catalog.Sections(course.Jurisdiction, locale) {
				mux.HandleFunc("GET "+legacyCourse+"/sections/"+section.ID,
					permanentRedirect(sectionPath(locale, course.Slug, section.Slug)))
			}
		}
	}

	const legacyExercise = "/de/uk/lessons/de-b1"
	mux.HandleFunc("GET "+legacyExercise, permanentRedirect(bankLoanExercisePath))
	mux.HandleFunc("POST "+legacyExercise, permanentRedirect(bankLoanExercisePath))
}

func redirectEntry(pathForLocale func(string) string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		locale := r.URL.Query().Get("lang")
		if supportsHomeLanguage(locale) {
			redirectPage(w, r, pathForLocale(locale), http.StatusPermanentRedirect)
			return
		}
		w.Header().Add("Vary", "Accept-Language")
		redirectPage(w, r, pathForLocale(preferredHomeLanguage(r)), http.StatusFound)
	}
}

func permanentRedirect(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		redirectPage(w, r, path, http.StatusPermanentRedirect)
	}
}

func redirectPage(w http.ResponseWriter, r *http.Request, path string, status int) {
	query := r.URL.Query()
	query.Del("lang")
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	http.Redirect(w, r, path, status)
}
