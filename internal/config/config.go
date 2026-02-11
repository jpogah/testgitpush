package config

import "os"

const defaultHTTPAddr = ":8080"

type Config struct {
	HTTPAddr string
}

func Load() Config {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = defaultHTTPAddr
	}

	return Config{HTTPAddr: addr}
}
