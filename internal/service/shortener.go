package service

import (
	"net/url"

	"url-shortener/internal/store"
	"url-shortener/internal/utils"
)

type ShortenerService struct {
	store *store.MemoryStore
}

func NewShortenerService(store *store.MemoryStore) *ShortenerService {
	return &ShortenerService{store: store}
}

func (s *ShortenerService) Shorten(longURL string) string {
	s.store.Mu.Lock()
	defer s.store.Mu.Unlock()

	if code, ok := s.store.ReverseMap[longURL]; ok {
		return code
	}

	code := utils.GenerateHash(longURL)
	s.store.UrlMap[code] = longURL
	s.store.ReverseMap[longURL] = code

	u, _ := url.Parse(longURL)
	s.store.DomainCnt[u.Host]++

	return code
}

func (s *ShortenerService) Resolve(code string) (string, bool) {
	s.store.Mu.RLock()
	defer s.store.Mu.RUnlock()

	val, ok := s.store.UrlMap[code]
	return val, ok
}
