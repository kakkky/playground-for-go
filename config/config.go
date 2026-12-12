package config

import "github.com/kelseyhightower/envconfig"

type Config struct {
	// Conventional variable through which the host passes the port to listen on
	HTTPPort string `envconfig:"PORT" default:"8080"`
	// The go command that builds user code; a relative path is resolved against the working directory at startup
	GoBin string `envconfig:"GO_BIN" default:"go"`
}

func NewConfig() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
