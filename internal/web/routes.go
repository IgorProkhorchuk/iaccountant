package web

import (
	"embed"
	"io"
	"io/fs"
	"net/http"

	"iaccountant/internal/content"
)

//go:embed lesson.js
var lessonScript string

//go:embed assets/home.css assets/home-hero.jpg
var homeAssets embed.FS

func NewRouter() *http.ServeMux {
	return newRouter(nil)
}

// NewPreviewRouter serves draft materials from the local content directory.
func NewPreviewRouter(files fs.FS) *http.ServeMux {
	return routerWithLibrary(content.NewLibrary(files, true))
}

func newRouter(files fs.FS) *http.ServeMux {
	return routerWithLibrary(content.NewLibrary(files, false))
}

func routerWithLibrary(library content.Library) *http.ServeMux {
	learning := learningRoutes{library: library}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", redirectEntry(homePath))
	mux.HandleFunc("GET /{locale}", renderHome)
	mux.HandleFunc("GET /{locale}/courses", renderCountrySelection)
	mux.HandleFunc("GET /{locale}/courses/{courseSlug}", learning.renderCourseContents)
	mux.HandleFunc("GET /{locale}/courses/{courseSlug}/languages", renderCourseLanguages)
	mux.HandleFunc("GET /{locale}/courses/{courseSlug}/sections/{sectionSlug}", learning.renderCourseSection)
	mux.HandleFunc("GET /{locale}/courses/{courseSlug}/sections/{sectionSlug}/practice", learning.renderLessonPractice)
	mux.Handle("POST /{locale}/courses/{courseSlug}/sections/{sectionSlug}/practice",
		http.NewCrossOriginProtection().Handler(http.HandlerFunc(learning.renderLessonPractice)))
	registerLegacyRedirects(mux)

	assets := http.FileServerFS(homeAssets)
	mux.Handle("GET /assets/home.css", assets)
	mux.Handle("GET /assets/home-hero.jpg", assets)

	mux.HandleFunc("GET "+bankLoanExercisePath, func(w http.ResponseWriter, r *http.Request) {
		renderLesson(w, r, postingForm{})
	})
	mux.HandleFunc("POST "+bankLoanExercisePath, gradePosting)
	mux.HandleFunc("GET /assets/de-b1.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = io.WriteString(w, lessonScript)
	})
	return mux
}
