package middleware

import (
	"go_task_api/internal/metrics"
	"net/http"
	"strconv"
	"time"
)

func MetricsMiddleware(m *metrics.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			m.ActiveRequests.Inc()
			defer m.ActiveRequests.Dec()

			start := time.Now()
			rw := NewResponseWriter(w)

			next.ServeHTTP(rw, r)

			endpoint := r.Pattern
			if endpoint == "" {
				endpoint = "unknown"
			}
			status := strconv.Itoa(rw.StatusCode)
			duration := time.Since(start).Seconds()

			m.HTTPRequests.WithLabelValues(r.Method, r.URL.Path, status).Inc()
			m.HTTPDuration.WithLabelValues(r.Method, endpoint).Observe(duration)

		})
	}
}
