package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type (
	// Config
	Config struct {
		App     App
		HTTP    HTTP
		Log     Log
		PG      PG
		Swagger Swagger
		BaseURL BaseURL
	}

	// App
	App struct {
		Name    string `env:"APP_NAME,required"`
		Version string `env:"APP_VERSION,required"`
	}

	// HTTP
	HTTP struct {
		Port           string `env:"HTTP_PORT,required"`
		UsePreforkMode bool   `env:"HTTP_USE_PREFORK_MODE" envDefault:"false"`
	}

	// Log
	Log struct {
		Level string `env:"LOG_LEVEL,required"`
	}

	// PG
	PG struct {
		PoolMax int    `env:"PG_POOL_MAX,required"`
		URL     string `env:"PG_URL,required"`
	}

	//Swagger
	Swagger struct {
		Enabled bool `env:"SWAGGER_ENABLED" envDefault:"false"`
	}

	BaseURL struct {
		URL string `env:"BASE_URL", required`
	}

)

func NewConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("Error while parsing config: %w", err)
	}
	return cfg, nil
}

