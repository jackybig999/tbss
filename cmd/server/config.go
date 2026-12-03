package main

import (
	"os"
	"strconv"
)

type Config struct {
	Port         int
	PortStr      string
	JWTSecret    string
	DBDir        string
	MldataPath   string
	UserdataPath string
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

	AppConfig = Config{
		Port:         port,
		PortStr:      portStr,
		JWTSecret:    jwtSecret,
		DBDir:        dbDir,
		MldataPath:   os.Getenv("MLDATA_PATH"),
		UserdataPath: os.Getenv("USERDATA_PATH"),
	}
	return &AppConfig
}
