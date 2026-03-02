package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

// SanitizedLogger is a middleware that logs HTTP requests
func SanitizedLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(ww, r)

		fmt.Printf("%s %s %s %d %s\n",
			r.Method,
			r.URL.Path,
			r.RemoteAddr,
			ww.Status(),
			time.Since(start),
		)
	})
}
