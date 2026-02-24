// Storage para guardar os dados do sistema, como usuários, tarefas, etc.
package storage

import (
	"sync"
)

type Storage struct {
	mu  sync.Mutex
	URL map[string]string
}

func (s *Storage)Save(code string, originalURL string) {
	
	s.mu.Lock()
	defer s.mu.Unlock()
	s.URL[code] = originalURL
}

func (s *Storage)Get(code string) (string, bool) {

	s.mu.Lock()
	defer s.mu.Unlock()
	url, exists := s.URL[code]
	if exists {
		return url, true
	}
	return "", false
}
