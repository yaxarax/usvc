package config

import "os"

type Config struct {
	Port string
}

func Load() Config {
	port, ok := os.LookupEnv("PORT")
	if !ok || port == "" {
		port = "8080"
	}

	return Config{
		Port: port,
	}
}
