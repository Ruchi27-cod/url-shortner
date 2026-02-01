package handler

import (
	"encoding/json"
	"net/http"
	"sort"
)

func TopDomains(w http.ResponseWriter, r *http.Request) {
	type kv struct {
		Key   string
		Value int
	}

	memStore.Mu.RLock()
	defer memStore.Mu.RUnlock()

	var pairs []kv
	for k, v := range memStore.DomainCnt {
		pairs = append(pairs, kv{k, v})
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Value > pairs[j].Value
	})

	result := make(map[string]int)
	for i := 0; i < len(pairs) && i < 3; i++ {
		result[pairs[i].Key] = pairs[i].Value
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
