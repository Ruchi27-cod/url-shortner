package handler

import (
	"url-shortener/internal/service"
	"url-shortener/internal/store"
)

var svc *service.ShortenerService
var memStore *store.MemoryStore

func Init(s *service.ShortenerService, m *store.MemoryStore) {
	svc = s
	memStore = m
}
