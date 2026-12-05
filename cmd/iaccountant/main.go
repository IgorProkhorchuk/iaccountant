package main

import (
	"log"
	"net/http"
	"time"

	"iaccountant/internal/web"
)

func main() {
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           web.NewRouter(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Сервер запущено на http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
