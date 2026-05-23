package config

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	BotToken     string
	AuthorizedID int64

	AlertEnabled       bool
	AlertInterval      time.Duration
	AlertCPUThreshold  float64
	AlertRAMThreshold  float64
	AlertDiskThreshold float64
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		return nil, errors.New("BOT_TOKEN belum diisi")
	}

	authorizedIDStr := os.Getenv("AUTHORIZED_ID")
	if authorizedIDStr == "" {
		return nil, errors.New("AUTHORIZED_ID belum diisi")
	}

	authorizedID, err := strconv.ParseInt(authorizedIDStr, 10, 64)
	if err != nil {
		return nil, errors.New("AUTHORIZED_ID tidak valid")
	}

	return &Config{
		BotToken:           botToken,
		AuthorizedID:       authorizedID,
		AlertEnabled:       getBool("ALERT_ENABLED", true),
		AlertInterval:      time.Duration(getInt("ALERT_INTERVAL_SECONDS", 60)) * time.Second,
		AlertCPUThreshold:  getFloat("ALERT_CPU_THRESHOLD", 90),
		AlertRAMThreshold:  getFloat("ALERT_RAM_THRESHOLD", 85),
		AlertDiskThreshold: getFloat("ALERT_DISK_THRESHOLD", 90),
	}, nil
}

func getBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getFloat(key string, fallback float64) float64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}

	return parsed
}