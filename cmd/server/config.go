package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port                  int
	PortStr               string
	JWTSecret             string
	DBDir                 string
	MldataPath            string
	UserdataPath          string
	RequestBodyLimitBytes int64
	CalculationRateLimit  int
	CalculationRateWindow time.Duration
	CORSAllowedOrigins    []string
}

func positiveIntEnv(name string, defaultValue int) int {
	value, err := strconv.Atoi(os.Getenv(name))
	if err != nil || value <= 0 {
		return defaultValue
	}
	return value
}

func positiveInt64Env(name string, defaultValue int64) int64 {
	value, err := strconv.ParseInt(os.Getenv(name), 10, 64)
	if err != nil || value <= 0 {
		return defaultValue
	}
	return value
}

func positiveSecondsEnv(name string, defaultValue int64) time.Duration {
	seconds, err := strconv.ParseInt(os.Getenv(name), 10, 64)
	if err != nil || seconds <= 0 || seconds > 24*60*60 {
		seconds = defaultValue
	}
	return time.Duration(seconds) * time.Second
}

func stringListEnv(name string) []string {
	var values []string
	for _, value := range strings.Split(os.Getenv(name), ",") {
		if value = strings.TrimSpace(value); value != "" && value != "*" {
			values = append(values, value)
		}
	}
	return values
}

var AppConfig Config

func LoadConfig() *Config {
	portStr := os.Getenv("PORT")
	if portStr == "" {
		portStr = "3456"
	}
	port, _ := strconv.Atoi(portStr)
	if port == 0 {
		port = 3456
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	dbDir := os.Getenv("DB_DIR")
	if dbDir == "" {
		dbDir = "database"
	}
	mldataPath := os.Getenv("MLDATA_PATH")
	if mldataPath == "" {
		mldataPath = filepath.Join(dbDir, "mldata.db")
	}
	userdataPath := os.Getenv("USERDATA_PATH")
	if userdataPath == "" {
		userdataPath = filepath.Join(dbDir, "userdata.db")
	}

	AppConfig = Config{
		Port:                  port,
		PortStr:               portStr,
		JWTSecret:             jwtSecret,
		DBDir:                 dbDir,
		MldataPath:            mldataPath,
		UserdataPath:          userdataPath,
		RequestBodyLimitBytes: positiveInt64Env("REQUEST_BODY_LIMIT_BYTES", 64*1024),
		CalculationRateLimit:  positiveIntEnv("CALCULATION_RATE_LIMIT", 30),
		CalculationRateWindow: positiveSecondsEnv("CALCULATION_RATE_WINDOW_SECONDS", 60),
		CORSAllowedOrigins:    stringListEnv("CORS_ALLOWED_ORIGINS"),
	}
	return &AppConfig
}
