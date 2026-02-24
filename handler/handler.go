// Package handler para lidar com as requisições HTTP relacionadas ao encurtamento de URLs.
package handler

import (
	"encoding/json"
	"net/http"
	"url_shortner/shortener"
)

type InputData struct {
	URLOriginal string `json:"original_url"`
}

type ShortURL struct {
	URLShort string `json:"url_short"`
}

type Handler struct {
	Shortener *shortener.Shortener
}

func (h *Handler) ShortenHandler(w http.ResponseWriter, r *http.Request) {
	var input InputData

	// 1. PRIMEIRO: Decode
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Erro ao encurtar URL", http.StatusInternalServerError)
		return
	}

	// 2. DEPOIS: Validação
	if input.URLOriginal == "" {
		http.Error(w, "URL original é obrigatória", http.StatusBadRequest)
		return
	}

	// 3. Encurtar
	code, err := h.Shortener.Shorten(input.URLOriginal)
	if err != nil {
		http.Error(w, "Erro ao encurtar URL", http.StatusInternalServerError)
		return
	}

	// 4. SÓ AQUI define header de resposta
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	fullURL := "http://localhost:8080/" + code
	response := ShortURL{URLShort: fullURL}
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) RedirectHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Path[1:] // Extrair o código da URL

		// Obter a URL original do armazenamento
		originalURL, err := h.Shortener.Resolve(code)
		if err != nil {
			http.Error(w, "URL não encontrada", http.StatusNotFound)
			return
		}

		// Redirecionar para a URL original
		http.Redirect(w, r, originalURL, http.StatusFound)
	}
}
