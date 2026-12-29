package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
)

const (
	defaultHost = "0.0.0.0"
	defaultPort = "8080"
)

type Config struct {
	Host string
	Port int
}

// Load reads the configuration from the HOST and PORT environment variables.
func Load() (Config, error) {
	rawPort := getEnv("PORT", defaultPort)
	port, err := strconv.Atoi(rawPort)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("invalid PORT %q: must be a number between 1 and 65535", rawPort)
	}

	return Config{Host: getEnv("HOST", defaultHost), Port: port}, nil
}

// Addr returns the host:port address to listen on.
func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
