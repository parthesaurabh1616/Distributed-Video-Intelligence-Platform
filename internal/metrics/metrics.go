package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	FramesProcessed = promauto.NewCounter(prometheus.CounterOpts{
		Name: "dvip_frames_processed_total",
		Help: "Total frames processed by the worker pool.",
	})

	ThreatsDetected = promauto.NewCounter(prometheus.CounterOpts{
		Name: "dvip_threats_detected_total",
		Help: "Total threat events detected and published.",
	})

	InferenceErrors = promauto.NewCounter(prometheus.CounterOpts{
		Name: "dvip_inference_errors_total",
		Help: "Total AI inference call failures.",
	})

	InferenceLatency = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "dvip_inference_latency_ms",
		Help:    "End-to-end frame inference latency in milliseconds.",
		Buckets: []float64{5, 10, 20, 30, 40, 50, 75, 100},
	})
)

func Serve(addr string) {
	http.Handle("/metrics", promhttp.Handler())
	http.Handle("/health", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`)) //nolint:errcheck
	}))
	http.ListenAndServe(addr, nil) //nolint:errcheck
}
