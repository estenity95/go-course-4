package config

import (
	"os"
)

type Config struct {
	PostgresDSN string
}

func Load() (Config, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"
	}

	return Config{
		PostgresDSN: dsn,
	}, nil
}
