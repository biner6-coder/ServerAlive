package config

import (
	"flag"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds the runtime configuration for the ServerAlive server.
type Config struct {
	UIPort      int
	AgentPort   int
	DataDir     string
	JWTSecret   string
	Healthcheck bool
}

// Load parses environment variables and optional CLI flags.
// Priority: CLI flag > Environment variable > Default value.
func Load() *Config {
	defaultUIPort := getEnvInt("SA_UI_PORT", getEnvInt("UI_PORT", 10100))
	defaultAgentPort := getEnvInt("SA_AGENT_PORT", getEnvInt("AGENT_PORT", 10101))
	defaultDataDir := getEnvStr("SA_DATA_DIR", "./data")
	defaultJWTSecret := getEnvStr("SA_JWT_SECRET", "")

	uiPort := flag.Int("ui-port", defaultUIPort, "Web UI HTTP/WebSocket listen port (default 10100)")
	agentPort := flag.Int("agent-port", defaultAgentPort, "Agent status receiver port (default 10101)")
	dataDir := flag.String("data-dir", defaultDataDir, "Directory for persistent SQLite database and uploaded assets")
	healthcheck := flag.Bool("healthcheck", false, "Probe local Web UI health endpoint and exit (used by Docker HEALTHCHECK)")
	flag.Parse()

	absDataDir, err := filepath.Abs(*dataDir)
	if err != nil {
		absDataDir = *dataDir
	}

	return &Config{
		UIPort:      *uiPort,
		AgentPort:   *agentPort,
		DataDir:     absDataDir,
		JWTSecret:   strings.TrimSpace(defaultJWTSecret),
		Healthcheck: *healthcheck,
	}
}

func getEnvStr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 && parsed <= 65535 {
			return parsed
		}
	}
	return fallback
}
