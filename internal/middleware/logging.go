package middleware

import (
	// "errors"
	"log"
	"net/http"
	"time"
)

type responseWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
	size        int
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	if rw.wroteHeader {
		return
	}
	rw.status = statusCode
	rw.wroteHeader = true
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriter) Write(data []byte) (int, error) {
	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}
	n, err := rw.ResponseWriter.Write(data)
	rw.size += n
	return n, err
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		start := time.Now()

		rw := &responseWriter{
			ResponseWriter: w,
			status:         http.StatusOK,
		}
		// err := errors.New("custom error")
		// panic(err) // recovery will be done, so that server will not shutdown


		defer func() {
			requestID := GetRequestID(r.Context())

			log.Printf(
				"request_id=%s method=%s path=%s status=%d size=%d duration=%v",
				requestID,
				r.Method,
				r.URL.Path,
				rw.status,
				rw.size,
				time.Since(start),
			)
		}()

		next.ServeHTTP(rw, r)
	})
}