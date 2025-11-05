package middlewares

import (
	"fmt"
	"net/http"
	"slices"
)

var allowedOrigin = []string{
	"https://localhost:3000",
	"https://testingsite.com",
}

func Cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		origin := r.Header.Get("Origin")
		fmt.Println(origin)
		if origin == "" || isOriginAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Origin", origin)
			next.ServeHTTP(w, r)

		} else {
			http.Error(w, "Now allowed by cors", http.StatusForbidden)
		}
	})
}
func isOriginAllowed(orign string) bool {
	return slices.Contains(allowedOrigin, orign)
}
