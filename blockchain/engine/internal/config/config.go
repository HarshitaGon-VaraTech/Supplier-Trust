package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port       int
	Token      string
	DockerHost string
}

func Load() (Config, error) {
	port := 8081
	if value := os.Getenv("ENGINE_PORT"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 65535 {
			return Config{}, fmt.Errorf("ENGINE_PORT must be between 1 and 65535")
		}
		port = parsed
	}
	token := os.Getenv("ENGINE_API_TOKEN")
	if len(token) < 32 || strings.ContainsAny(token, " \t\r\n") || token == "replace-with-generated-token" {
		return Config{}, fmt.Errorf("ENGINE_API_TOKEN must be a non-placeholder token of at least 32 characters without whitespace")
	}
	return Config{Port: port, Token: token}, nil
}
