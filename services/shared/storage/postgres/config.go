package postgres

// Config is the connection to a service's own database.
type Config struct {
	Database string `yaml:"database"  validate:"required"                 env:"POSTGRES_DB"`
	Username string `yaml:"username"  validate:"required"                 env:"POSTGRES_USER"`
	Password string `yaml:"password"  validate:"required"                 env:"POSTGRES_PASSWORD"`
	Host     string `yaml:"host"      validate:"required,hostname|ip"     env:"POSTGRES_HOST"`
	Port     int    `yaml:"port"      validate:"required,min=1,max=65535" env:"POSTGRES_PORT"`
	MinConns int    `yaml:"min_conns" validate:"min=0"                    env:"POSTGRES_MIN_CONNS"`
	MaxConns int    `yaml:"max_conns" validate:"required,min=1"           env:"POSTGRES_MAX_CONNS"`
	MigPath  string `yaml:"mig_path" validate:"required" env:"POSTGRES_MIG_PATH"`
}
