package middlewares

import "net/http"

// MaxBodySize caps how much of a request body the handlers can read.
//
// Without it a single request can decide how much memory the process uses: a
// 58 MB body pushes a JSON decode to roughly 180 MB of resident memory, and
// nothing stops a client from sending it over and over.
func MaxBodySize(limit int64) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, limit)

			next.ServeHTTP(w, r)
		})
	}
}
