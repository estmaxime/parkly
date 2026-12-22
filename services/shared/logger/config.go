package logger

// The values of Config.Format.
const (
	// FormatJSON writes one JSON object a line, for a log store.
	FormatJSON = "json"
	// FormatConsole writes coloured text, for a person at a terminal.
	FormatConsole = "console"
)

// Config is how much a service logs, and how.
type Config struct {
	Level  string `yaml:"level"  validate:"oneof=debug info warn error" env:"LOG_LEVEL"  env-default:"info"`
	Format string `yaml:"format" validate:"oneof=json console"          env:"LOG_FORMAT" env-default:"json"`
}
