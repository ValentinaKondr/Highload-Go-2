package main

import (
	"os"
	"strconv"
)

type Config struct {
	Port string

	S3Endpoint  string
	S3AccessKey string
	S3SecretKey string
	S3Bucket    string
	S3UseSSL    bool

	RateRPS   int
	RateBurst int
}

func LoadConfig() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		S3Endpoint:  getEnv("MINIO_ENDPOINT", "minio:9000"),
		S3AccessKey: getEnv("MINIO_ACCESS_KEY", "minioadmin"),
		S3SecretKey: getEnv("MINIO_SECRET_KEY", "minioadmin"),
		S3Bucket:    getEnv("MINIO_BUCKET", "users"),
		S3UseSSL:    getEnvBool("MINIO_USE_SSL", false),

		RateRPS:   getEnvInt("RATE_RPS", 1000),
		RateBurst: getEnvInt("RATE_BURST", 5000),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func getEnvBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
