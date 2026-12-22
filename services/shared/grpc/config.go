package grpc

import "time"

// ServerConfig is where a service listens for gRPC. The port is internal: the
// gateway never routes to it.
type ServerConfig struct {
	Host string `yaml:"host" validate:"required,hostname_rfc1123|ip" env:"GRPC_HOST" env-default:"0.0.0.0"`
	Port string `yaml:"port" validate:"required"                     env:"GRPC_PORT" env-default:"50051"`
}

// ClientConfig is how a service reaches another one. A service has one per
// service it calls, each with its own env-prefix (USER_SERVICE_ADDRESS).
type ClientConfig struct {
	// Address is host:port. In Kubernetes it must name a headless service, so DNS
	// returns every pod and calls are spread over them.
	Address string `yaml:"address" validate:"required" env:"ADDRESS"`
	// Timeout bounds one call, its retries included.
	Timeout time.Duration `yaml:"timeout" validate:"gt=0" env:"TIMEOUT" env-default:"2s"`
}
