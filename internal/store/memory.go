package store

import "sync"

type MemoryStore struct {
	UrlMap     map[string]string
	ReverseMap map[string]string
	DomainCnt  map[string]int
	Mu         sync.RWMutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		UrlMap:     make(map[string]string),
		ReverseMap: make(map[string]string),
		DomainCnt:  make(map[string]int),
	}
}
