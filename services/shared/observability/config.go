package observability

import "github.com/estmaxime/parkly/services/shared/logger"

// Config is what a service tells the outside about itself, and where.
type Config struct {
	// Environment tells the same service in two places apart, such as staging and production.
	Environment string        `yaml:"environment" validate:"required" env:"ENVIRONMENT" env-default:"development"`
	Log         logger.Config `yaml:"log"`
	Tracing     TracingConfig `yaml:"tracing"`
	Metrics     MetricsConfig `yaml:"metrics"`
}

// TracingConfig is where a service sends its traces.
type TracingConfig struct {
	// OTLPEndpoint takes traces over OTLP/gRPC, such as http://localhost:4317: Jaeger, or an
	// OpenTelemetry Collector. An https URL turns TLS on. Without one, no trace is recorded.
	OTLPEndpoint string `yaml:"otlp_endpoint" validate:"omitempty,http_url" env:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	// SampleRatio is the share of traces that are recorded. The service where a trace starts
	// decides for all of them. 0 means the default, 1: leave OTLPEndpoint empty to record none.
	SampleRatio float64 `yaml:"sample_ratio" validate:"gt=0,lte=1" env:"OTEL_TRACES_SAMPLER_ARG" env-default:"1"`
}

// MetricsConfig is where Prometheus reads a service's metrics: GET /metrics on a port of its
// own, which the gateway never routes to.
type MetricsConfig struct {
	Host string `yaml:"host" validate:"required,hostname_rfc1123|ip" env:"METRICS_HOST" env-default:"0.0.0.0"`
	Port string `yaml:"port" validate:"required"                     env:"METRICS_PORT" env-default:"9464"`
}
