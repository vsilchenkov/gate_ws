package metrics

import (
	"context"
	"gate_ws/app/internal/lib/logging"
	"time"
)

type Metric interface {
	Collect(ctx context.Context) error
	Name() string
}

type Config struct {
	Interval int // seconds
}

type Metrics struct {
	config  *Config
	logger  logging.Logger
	metrics []Metric
}

func New(metrics []Metric, c *Config, l logging.Logger) *Metrics {
	return &Metrics{
		config:  c,
		logger:  l,
		metrics: metrics,
	}
}

func (m *Metrics) Start(ctx context.Context) error {

	const op = "metrics.Metrics.Start"

	ticker := time.NewTicker(time.Duration(m.config.Interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			for _, metric := range m.metrics {
				go m.Collect(ctx, metric)
			}
		case <-ctx.Done():
			m.logger.Info("Metrics collection stopped",
				m.logger.Op(op))
			return nil
		}

	}
}

func (m *Metrics) Collect(ctx context.Context, metric Metric) {
	defer func() {
		if r := recover(); r != nil {
			m.logger.Error("Panic in metric collection",
				m.logger.Str("name",metric.Name()),
				m.logger.Any("panic", r))
		}
	}()
	metric.Collect(ctx)
}
