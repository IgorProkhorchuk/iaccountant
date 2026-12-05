package web

import (
	"net/http"

	"github.com/a-h/templ"
)

func NewRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /de/uk/lessons/de-b1", templ.Handler(lessonDEB1()))
	return mux
}
