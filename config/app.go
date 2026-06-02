package config

import "os"

func GetDBPath() string {
	path := os.Getenv("DB_PATH")
	if path == "" {
		return "./logistics.db"
	}
	return path
}

func GetPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		return "8080"
	}
	return port
}

func GetAppEnv() string {
	env := os.Getenv("APP_ENV")
	if env == "" {
		return "development"
	}
	return env
}
