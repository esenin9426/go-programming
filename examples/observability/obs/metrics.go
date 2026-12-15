package obs

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/trace"
)

// HTTPMetrics — метрики RED (Rate, Errors, Duration) для HTTP-сервиса.
type HTTPMetrics struct {
	requests *prometheus.CounterVec
	duration *prometheus.HistogramVec
	inflight prometheus.Gauge
}

// NewHTTPMetrics регистрирует метрики в reg. Свой реестр, а не глобальный
// prometheus.DefaultRegisterer, — чтобы тесты не мешали друг другу.
func NewHTTPMetrics(reg prometheus.Registerer) *HTTPMetrics {
	m := &HTTPMetrics{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "HTTP-запросы по маршруту и коду ответа.",
		}, []string{"method", "route", "code"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "http_request_duration_seconds",
			Help: "Время обработки HTTP-запроса.",
			// Границы под API с LLM: от быстрых проверок до долгой генерации.
			Buckets: []float64{.005, .025, .1, .25, .5, 1, 2.5, 5, 10, 30, 60},
		}, []string{"method", "route"}),
		inflight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Запросы, которые обрабатываются сейчас.",
		}),
	}
	reg.MustRegister(m.requests, m.duration, m.inflight)
	return m
}

// Wrap оборачивает mux. Метка route — шаблон маршрута ("GET /v1/notes/{id}"),
// а не путь: путь с ID дал бы по временному ряду на каждую заметку, и
// Prometheus закончился бы по памяти (взрыв кардинальности).
func (m *HTTPMetrics) Wrap(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, route := mux.Handler(r)
		if route == "" {
			route = "unmatched"
		}
		m.inflight.Inc()
		defer m.inflight.Dec()

		rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		start := time.Now()
		mux.ServeHTTP(rec, r)

		m.requests.WithLabelValues(r.Method, route, strconv.Itoa(rec.code)).Inc()
		obs := m.duration.WithLabelValues(r.Method, route)
		// Exemplar — ссылка из точки гистограммы на конкретный трейс: на графике
		// задержек в Grafana можно щёлкнуть по медленному запросу.
		if sc := trace.SpanContextFromContext(r.Context()); sc.IsSampled() {
			obs.(prometheus.ExemplarObserver).ObserveWithExemplar(
				time.Since(start).Seconds(), prometheus.Labels{"trace_id": sc.TraceID().String()})
			return
		}
		obs.Observe(time.Since(start).Seconds())
	})
}

type statusRecorder struct {
	http.ResponseWriter
	code        int
	wroteHeader bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if !r.wroteHeader {
		r.code, r.wroteHeader = code, true
	}
	r.ResponseWriter.WriteHeader(code)
}

// Unwrap нужен http.ResponseController: без него Flush для SSE-стриминга
// и SetWriteDeadline не доберутся до настоящего ResponseWriter.
func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// LLMMetrics — метрики вызовов модели: без них непонятно, куда уходят токены
// и почему ответ медленный.
type LLMMetrics struct {
	Tokens   *prometheus.CounterVec   // model, kind=prompt|completion
	Duration *prometheus.HistogramVec // model, code
}

func NewLLMMetrics(reg prometheus.Registerer) *LLMMetrics {
	m := &LLMMetrics{
		Tokens: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "llm_tokens_total",
			Help: "Токены по модели и виду.",
		}, []string{"model", "kind"}),
		Duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "llm_request_duration_seconds",
			Help:    "Время ответа модели.",
			Buckets: prometheus.ExponentialBuckets(0.05, 2, 12), // 50 мс … 102 с
		}, []string{"model", "code"}),
	}
	reg.MustRegister(m.Tokens, m.Duration)
	return m
}
