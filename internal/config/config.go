package config

import "os"

type Config struct {
	Port          string
	Model         string
	APIKey        string
	BaseURL       string
	DatabasePath  string
	FrontendURL   string
	SystemPrompt  string
	MaxToolRounds int
	MCPServers    string
}

func Load() *Config {
	return &Config{
		Port:          getEnv("PORT", "8080"),
		Model:         getEnv("AURORA_MODEL", "deepseek-v4-pro"),
		APIKey:        getEnv("DEEPSEEK_API_KEY", getEnv("OPENAI_API_KEY", "")),
		BaseURL:       getEnv("AURORA_BASE_URL", "https://api.deepseek.com"),
		DatabasePath:  getEnv("DATABASE_PATH", "data/methys.db"),
		FrontendURL:   getEnv("FRONTEND_URL", "http://localhost:3000"),
		MaxToolRounds: 15,
		MCPServers:    getEnv("MCP_SERVERS", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
