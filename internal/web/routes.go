package web

import (
	"embed"
	"io"
	"net/http"
)

//go:embed lesson.js
var lessonScript string

//go:embed assets/home.css assets/home-hero.jpg
var homeAssets embed.FS

func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", renderHome)
	mux.HandleFunc("GET /learn", renderCountrySelection)
	mux.HandleFunc("GET /{country}/{lang}", renderCourseContents)
	mux.HandleFunc("GET /{country}/{lang}/sections/{section}", renderCourseSection)
	assets := http.FileServerFS(homeAssets)
	mux.Handle("GET /assets/home.css", assets)
	mux.Handle("GET /assets/home-hero.jpg", assets)

	mux.HandleFunc("GET "+lessonPath, func(w http.ResponseWriter, r *http.Request) {
		renderLesson(w, r, postingForm{})
	})
	mux.HandleFunc("POST "+lessonPath, gradePosting)
	mux.HandleFunc("GET /assets/de-b1.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = io.WriteString(w, lessonScript)
	})
	return mux
}
