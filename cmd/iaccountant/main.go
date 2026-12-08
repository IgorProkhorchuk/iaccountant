package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"iaccountant/internal/web"
)

func main() {
	preview := flag.Bool("preview", false, "show draft materials from the local content directory")
	flag.Parse()
	handler := web.NewRouter()
	if *preview {
		handler = web.NewPreviewRouter(os.DirFS("internal/content"))
	}
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Сервер запущено на http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
