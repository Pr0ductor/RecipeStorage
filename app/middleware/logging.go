package middleware

import (
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func generateRequestID() string {
	now := time.Now().UnixNano()
	rnd := rand.Int63()
	return strconv.FormatInt(now, 36) + "-" + strconv.FormatInt(rnd, 36)
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			reqID = generateRequestID()
		}

		w.Header().Set("X-Request-ID", reqID)

		lrw := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(lrw, r)

		duration := time.Since(start)

		log.Printf(
			"request_id=%s method=%s path=%s status=%d duration=%s",
			reqID,
			r.Method,
			r.URL.Path,
			lrw.status,
			duration,
		)
	})
}
