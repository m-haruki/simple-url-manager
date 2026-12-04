package config

import "github.com/caarlos0/env/v11"

type Config struct {
	DatabaseURL string `env:"DATABASE_URL,notEmpty,required"`
	AppEnv      string `env:"APP_ENV" envDefault:"prod"`
	Port        int    `env:"PORT" envDefault:"3000"`
}

func Load() (Config, error) {
	var config Config
	err := env.Parse(&config)
	return config, err
}
