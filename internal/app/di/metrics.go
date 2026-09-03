package di

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/winterkl/shift-compliance-engine/internal/metric"
)

func (c *Container) NewGatherer() prometheus.Gatherer {
	if c.gatherer == nil {
		reg := prometheus.NewRegistry()
		reg.MustRegister(
			collectors.NewGoCollector(),
			collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		)
		c.gatherer = reg
	}

	return c.gatherer
}

func (c *Container) NewRegisterer() prometheus.Registerer {
	if c.registerer == nil {
		c.registerer = prometheus.WrapRegistererWith(
			prometheus.Labels{
				metric.LabelService: c.cfg.App.Service,
				metric.LabelEnv:     c.cfg.App.Env,
			}, c.NewGatherer().(*prometheus.Registry),
		)
	}

	return c.registerer
}

func (c *Container) NewHttpMetrics() *metric.HTTPMetrics {
	if c.http == nil {
		c.http = metric.NewHTTPMetrics(c.NewRegisterer())
	}
	return c.http
}
