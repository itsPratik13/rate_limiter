package monitoring

import (
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
)

type Algorithm string

const (
	SlidingLog           Algorithm = "sliding_log"
	SlidingWindowCounter Algorithm = "sliding_window_counter"
	LeakyBucket          Algorithm = "leaky_bucket"
	FixedWindow         Algorithm = "fixed_window"
)

type Metrics struct {
	allowedRequests    *prometheus.CounterVec
	notAllowedRequests *prometheus.CounterVec
	errorRequests      *prometheus.CounterVec
}

func NewMetrics(reg prometheus.Registerer) (*Metrics, error) {

	m := &Metrics{
		allowedRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "allowed_request",
			Help: "This metric allows to get the total number of allowed requests",
		}, []string{"algorithm"}),
		notAllowedRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "not_allowed_request",
			Help: "This metric allows to get the total number of not allowed requests",
		}, []string{"algorithm"}),
		errorRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "error_request",
			Help: "This metric allowes to get the total number of error requests",
		}, []string{"algorithm"}),
	}
	if err := reg.Register(m.allowedRequests); err != nil {
		return nil, fmt.Errorf("Got error in metrics: %w", err)
	}
	if err := reg.Register(m.notAllowedRequests); err != nil {
		//roll back the first registration if 2nd fails as we don't want that
		reg.Unregister(m.allowedRequests)
		return nil, fmt.Errorf("Got error in metrics: %w", err)
	}
	if err := reg.Register(m.errorRequests); err != nil {
		reg.Unregister(m.allowedRequests)
		reg.Unregister(m.notAllowedRequests)
		return nil, fmt.Errorf("Got error in metrics: %w", err)
	}

	return m, nil
}

func (a Algorithm) IsValidAlgorithm() bool {
	switch a {
	case SlidingWindowCounter, SlidingLog, LeakyBucket,FixedWindow:
		return true
	default:
		return false
	}
}

func (m *Metrics) IncrementAllowedRequest(algorithm Algorithm) {
	if !algorithm.IsValidAlgorithm() {
		return
	}
	m.allowedRequests.WithLabelValues(string(algorithm)).Inc()

}
func (m *Metrics) IncrementNotAllowedRequest(algorithm Algorithm) {
	if !algorithm.IsValidAlgorithm() {
		return
	}
	m.notAllowedRequests.WithLabelValues(string(algorithm)).Inc()
}
func (m *Metrics) IncrementErrorRequest(algorithm Algorithm) {
	if !algorithm.IsValidAlgorithm() {
		return
	}
	m.notAllowedRequests.WithLabelValues(string(algorithm)).Inc()
}
