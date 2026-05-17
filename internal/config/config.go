package config

import (
	"os"
	"strconv"
)

type Config struct {
	KafkaBrokers  string
	KafkaTopic    string
	RedisAddr     string
	AIServiceAddr string
	WorkerCount   int
	CameraCount   int
	MetricsPort   string
}

func Load() *Config {
	return &Config{
		KafkaBrokers:  getEnv("KAFKA_BROKERS", "localhost:9092"),
		KafkaTopic:    getEnv("KAFKA_TOPIC", "threat-events"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		AIServiceAddr: getEnv("AI_SERVICE_ADDR", "localhost:8000"),
		WorkerCount:   getEnvInt("WORKER_COUNT", 20),
		CameraCount:   getEnvInt("CAMERA_COUNT", 50),
		MetricsPort:   getEnv("METRICS_PORT", ":9090"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
