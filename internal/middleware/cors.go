package middleware

import "net/http"

const (
	allowedOrigins = "*"

	allowedMethods = "GET, POST, PUT, DELETE, OPTIONS"

	allowedHeaders = "Content-Type, Authorization"
)

// CORS adds Cross-Origin Resource Sharing headers to HTTP responses.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigins)
		w.Header().Set("Access-Control-Allow-Methods", allowedMethods)
		w.Header().Set("Access-Control-Allow-Headers", allowedHeaders)

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
