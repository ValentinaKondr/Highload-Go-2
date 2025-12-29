package metrics

import (
	"net/http"
	"strconv"
	"time"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		endpoint := routeTemplate(r)
		sw := &statusWriter{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		RequestsTotal.WithLabelValues(r.Method, endpoint).Inc()

		next.ServeHTTP(sw, r)

		duration := time.Since(start).Seconds()
		RequestDuration.WithLabelValues(r.Method, endpoint).Observe(duration)

		if sw.status >= 400 {
			ErrorsTotal.WithLabelValues(
				r.Method,
				endpoint,
				strconv.Itoa(sw.status),
			).Inc()
		}
	})
}
