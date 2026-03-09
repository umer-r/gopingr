package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	NoOfServicesGauge     prometheus.Gauge
	CurrentlyUpServices   *prometheus.GaugeVec
	MonitoringCyclesCount prometheus.Counter
	RequestDuration       *prometheus.HistogramVec
}

func NewMetrics(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		NoOfServicesGauge: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Namespace: "gopingr",
				Name:      "services_total",
				Help:      "Total number of services configured for monitoring.",
			},
		),

		CurrentlyUpServices: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: "gopingr",
				Name:      "services_up",
				Help:      "Total number of services that have passed monitoring checks at a time, considered up.",
			},
			[]string{"service"},
		),

		RequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: "gopingr",
				Name:      "request_latency_seconds",
				Help:      "Request latency (seconds) for service health checks.",
				// sensible default buckets: ms -> sec
				Buckets: []float64{
					0.025, // 25ms
					0.05,  // 50ms
					0.1,   // 100ms
					0.25,  // 250ms
					0.5,   // 500ms
					1.0,   // 1s
					2.5,
					5.0,
					10.0,
					30.0,
					60.0,
				},
			},
			[]string{"service", "outcome"}, // outcome = "success" | "failure"
		),

		MonitoringCyclesCount: prometheus.NewCounter(
			prometheus.CounterOpts{
				Namespace: "gopingr",
				Name:      "monitoring_cycles_total",
				Help:      "Total number of monitoring cycles completed.",
			},
		),
	}

	reg.MustRegister(
		m.NoOfServicesGauge,
		m.CurrentlyUpServices,
		m.RequestDuration,
		m.MonitoringCyclesCount,
	)

	return m
}
