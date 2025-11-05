package middlewares

import (
	"compress/gzip"
	"net/http"
	"strings"
)

func Compression(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.Header.Get(""), "gzip") {
			gz := gzip.NewWriter(w)
			defer gz.Close()
		}
		next.ServeHTTP(w, r)
	})
}
