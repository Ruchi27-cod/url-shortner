package handler

import "net/http"

func Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Path[1:]

	if code == "" || code == "shorten" || code == "metrics" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if longURL, ok := svc.Resolve(code); ok {
		http.Redirect(w, r, longURL, http.StatusFound)
		return
	}

	w.WriteHeader(http.StatusNotFound)
}
