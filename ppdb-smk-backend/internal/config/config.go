package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerPort  string
	ServerMode  string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	DBSSLMode   string
	JWTSecret   string
	JWTExpire   time.Duration
	UploadDir   string
	UploadMaxMB int64
	SchoolName  string
	SchoolYear  string
}

func Load() *Config {
	port := getEnv("SERVER_PORT", "8080")
	mode := getEnv("SERVER_MODE", "development")
	expireHours, _ := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))
	maxMB, _ := strconv.ParseInt(getEnv("UPLOAD_MAX_SIZE", "2097152"), 10, 64)

	return &Config{
		ServerPort:  port,
		ServerMode:  mode,
		DBHost:      getEnv("DB_HOST", "localhost"),
		DBPort:      getEnv("DB_PORT", "5432"),
		DBUser:      getEnv("DB_USER", "postgres"),
		DBPassword:  getEnv("DB_PASSWORD", "postgres"),
		DBName:      getEnv("DB_NAME", "ppdb_smk"),
		DBSSLMode:   getEnv("DB_SSL_MODE", "disable"),
		JWTSecret:   getEnv("JWT_SECRET", "change-this-secret-key"),
		JWTExpire:   time.Duration(expireHours) * time.Hour,
		UploadDir:   getEnv("UPLOAD_DIR", "./uploads"),
		UploadMaxMB: maxMB,
		SchoolName:  getEnv("SCHOOL_NAME", "SMK Negeri 1"),
		SchoolYear:  getEnv("SCHOOL_YEAR", "2026/2027"),
	}
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=Asia/Jakarta",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
