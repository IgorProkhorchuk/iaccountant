package web

import (
	_ "embed"
	"io"
	"net/http"
)

//go:embed lesson.js
var lessonScript string

func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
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
