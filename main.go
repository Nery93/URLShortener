package main

import (
	"net/http"
	"url_shortner/handler"
	"url_shortner/shortener"
	"url_shortner/storage"
)

func main() {
	// 1. Criar Storage
	storage := &storage.Storage{
		URL: make(map[string]string),
	}

	// 2. Criar Shortener
	shortener := &shortener.Shortener{
		Storage: storage,
	}

	// 3. Criar Handler
	handler := &handler.Handler{
		Shortener: shortener,
	}

	// 4. Configurar rotas e iniciar servidor HTTP
	http.HandleFunc("/shorten", handler.ShortenHandler)
	http.HandleFunc("/", handler.RedirectHandler())
	http.ListenAndServe(":8080", nil)
}
