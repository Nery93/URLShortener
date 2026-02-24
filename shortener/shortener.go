// Shortener é um pacote que fornece funcionalidades para encurtar URLs.
// Ele oferece uma interface simples para criar URLs curtas a partir de URLs longas,
// facilitando o compartilhamento de links. O pacote pode ser utilizado em aplicações web,
// redes sociais ou qualquer cenário onde seja necessário reduzir o comprimento de uma URL
// para facilitar o acesso e a memorização.
package shortener

import (
	"url_shortner/storage"
	"math/rand"
	"errors"	
)

type Shortener struct {
	Storage *storage.Storage
}

func (s *Shortener) Shorten(originalURL string) (string, error) {
	

	for i := 0; i < 10; i++ {
		code := GenerateCode()
		if _, exists := s.Storage.Get(code); !exists {
			s.Storage.Save(code, originalURL)
			return code, nil
		}
	}

	return "", errors.New("não foi possível gerar um código único")
}

func GenerateCode() string {

	const letters = "abcdefghijklmnopqrstuvwxyz"
	code := make([]byte, 6)

	for i := 0; i < 6; i++ {
		// Gerar um código aleatório de 6 caracteres
		char := letters[rand.Intn(len(letters))]
		code[i] = char
	}
	return string(code)
}

func (s *Shortener) Resolve(code string) (string, error) {
	originalURL, exists := s.Storage.Get(code)
	if !exists {
		return "", errors.New("código não encontrado")
	}
	return originalURL, nil
}
