package observability

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	Registry       *prometheus.Registry
	UpdatesTotal   *prometheus.CounterVec
	ThrottledTotal *prometheus.CounterVec
	ErrorsTotal    *prometheus.CounterVec
	AccountState   *prometheus.GaugeVec
	QueueDepth     prometheus.Gauge
}

func NewMetrics(namespace string) *Metrics {
	reg := prometheus.NewRegistry()
	m := &Metrics{
		Registry: reg,
		UpdatesTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "updates_total",
			Help:      "MTProto updates ingested per account and event kind.",
		}, []string{"account_id", "kind"}),
		ThrottledTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "throttled_total",
			Help:      "Events dropped by throttling middleware per account.",
		}, []string{"account_id", "kind"}),
		ErrorsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Name:      "errors_total",
			Help:      "Errors per account and stage.",
		}, []string{"account_id", "stage"}),
		AccountState: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "account_online",
			Help:      "1 when account worker is online, 0 otherwise.",
		}, []string{"account_id"}),
		QueueDepth: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace,
			Name:      "fanin_queue_depth",
			Help:      "Current number of buffered envelopes waiting in the shared fan-in queue.",
		}),
	}
	reg.MustRegister(m.UpdatesTotal, m.ThrottledTotal, m.ErrorsTotal, m.AccountState, m.QueueDepth)
	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{})
}
