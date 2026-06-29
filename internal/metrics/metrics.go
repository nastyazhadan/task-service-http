package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type HTTPMetrics struct {
	Requests *prometheus.CounterVec
	Errors   *prometheus.CounterVec
	Duration *prometheus.HistogramVec
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func NewHTTPMetrics(reg prometheus.Registerer) *HTTPMetrics {
	m := &HTTPMetrics{
		Requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "task_service_http_requests_total",
			Help: "Total HTTP requests.",
		}, []string{"method", "path", "status"}),

		Errors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "task_service_http_errors_total",
			Help: "Total HTTP errors.",
		}, []string{"method", "path", "status"}),

		Duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "task_service_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"}),
	}

	reg.MustRegister(m.Requests, m.Errors, m.Duration)
	return m
}

func (m *HTTPMetrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rw, r)

		status := strconv.Itoa(rw.status)
		path := routePattern(r)

		m.Requests.WithLabelValues(r.Method, path, status).Inc()
		if rw.status >= http.StatusBadRequest {
			m.Errors.WithLabelValues(r.Method, path, status).Inc()
		}

		m.Duration.WithLabelValues(r.Method, path).Observe(time.Since(start).Seconds())
	})
}

func (r *statusRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func routePattern(r *http.Request) string {
	if r.Pattern != "" {
		return r.Pattern
	}

	return r.URL.Path
}
