package monitoring

import (
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	allowedRequests    *prometheus.CounterVec
	notAllowedRequests *prometheus.CounterVec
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
	}
	if err := reg.Register(m.allowedRequests); err != nil {
		return nil,fmt.Errorf("Got error in metrics: %w", err)
	}
	 if err := reg.Register(m.notAllowedRequests); err != nil {
		//roll back the first registration if 2nd fails as we don't want that 
		reg.Unregister(m.allowedRequests)
		return nil,fmt.Errorf("Got error in metrics: %w", err)
	}

	return m, nil
}
