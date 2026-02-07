package metrics

import (
	"context"
	"gate_ws/app/internal/lib/logging"
	"gate_ws/app/internal/models"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const NameHubMetrics = "Metric hub"

type HubMetrics struct {
	hub                models.Hub
	logger             logging.Logger
	activeDevicesGauge prometheus.Gauge
}

func NewHubMetrics(h models.Hub, l logging.Logger) *HubMetrics {

	return &HubMetrics{
		hub:    h,
		logger: l,
		activeDevicesGauge: promauto.NewGauge(prometheus.GaugeOpts{
			Name: "active_devices_total",
			Help: "Total number of active devices",
		}),
	}
}

func (h *HubMetrics) Collect(ctx context.Context) error {

	// const op = "metrics.hub.Start"
	// d.logger.Debug("Collect metric",
	// 	d.logger.Str("name", NameHubMetrics),
	// 	d.logger.Op(op))

	h.activeDevicesGauge.Set(float64(h.hub.Count()))
	return nil
}

func  (h *HubMetrics) Name() string {
	return NameHubMetrics
}