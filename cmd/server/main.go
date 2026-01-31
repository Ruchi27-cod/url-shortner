package main

import (
	"log"
	"net/http"

	"url-shortener/internal/handler"
	"url-shortener/internal/service"
	"url-shortener/internal/store"
)

func main() {
	memStore := store.NewMemoryStore()
	shortenerService := service.NewShortenerService(memStore)

	handler.Init(shortenerService, memStore)

	http.HandleFunc("/shorten", handler.ShortenURL)
	http.HandleFunc("/metrics/top-domains", handler.TopDomains)
	http.HandleFunc("/", handler.Redirect)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
