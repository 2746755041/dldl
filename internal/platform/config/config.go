package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	ServiceName string `json:"serviceName"`
	ListenAddr  string `json:"listenAddr"`
	LogLevel    string `json:"logLevel"`
	DBPath      string `json:"dbPath"`
}

func Load() Config {
	cfg := Config{
		ServiceName: getenv("DLDL_SERVICE_NAME", "gateway"),
		ListenAddr:  getenv("DLDL_LISTEN_ADDR", ":9000"),
		LogLevel:    getenv("DLDL_LOG_LEVEL", "INFO"),
		DBPath:      getenv("DLDL_DB_PATH", "run/localstack.db"),
	}

	if raw := os.Getenv("DLDL_CONFIG_JSON"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}

	return cfg
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
