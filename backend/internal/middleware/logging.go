package middleware

import (
	"log"
	"net/http"
	"time"
)

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
	bytesWritten int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

func (lrw *loggingResponseWriter) Write(b []byte) (int, error) {
	if lrw.statusCode == 0 {
		lrw.statusCode = http.StatusOK
	}
	n, err := lrw.ResponseWriter.Write(b)
	lrw.bytesWritten += n
	return n, err
}

// RequestLogger logs request details when debug is enabled.
// NOTE: Does not log request bodies to avoid leaking sensitive data.
func RequestLogger(debug bool) func(http.Handler) http.Handler {
	if !debug {
		return func(next http.Handler) http.Handler { return next }
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			lrw := &loggingResponseWriter{ResponseWriter: w}

			next.ServeHTTP(lrw, r)

			duration := time.Since(start)
			username := GetUsernameFromContext(r)
			if username == "" {
				username = "anonymous"
			}

			log.Printf("DEBUG request: method=%s path=%s status=%d bytes=%d user=%s duration=%s",
				r.Method,
				r.URL.Path,
				lrw.statusCode,
				lrw.bytesWritten,
				username,
				duration,
			)
		})
	}
}
