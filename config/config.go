package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort     string
	DatabaseURL    string
	DatabaseType   string
	JWTSecret      string
	YuanBaoAPIKey  string
	YuanBaoBaseURL string
}

func LoadConfig() *Config {
	// 加载.env文件
	godotenv.Load()

	return &Config{
		ServerPort:     getEnv("SERVER_PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", "sqlite://chat.db"),
		DatabaseType:   getEnv("DATABASE_TYPE", "sqlite"),
		JWTSecret:      getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		YuanBaoAPIKey:  getEnv("YUANBAO_API_KEY", ""),
		YuanBaoBaseURL: getEnv("YUANBAO_BASE_URL", "https://api.yuanbao.ai"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}