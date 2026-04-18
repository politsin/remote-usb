package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"remote-usb-macos/internal/dotenv"
)

type Config struct {
	AttachCommand  string
	ClientID       string
	ClientName     string
	ClientPlatform string
	DetachCommand  string
	LeaseTTL       time.Duration
	ServerURL      string
	StateDir       string
}

func Load(path string) (Config, error) {
	if path != "" {
		if err := dotenv.LoadFile(path); err != nil {
			return Config{}, err
		}
	}

	stateDir := envOrDefault("REMOTE_USB_STATE_DIR", ".state")
	stateDir, err := filepath.Abs(stateDir)
	if err != nil {
		return Config{}, err
	}

	ttlSeconds, err := strconv.Atoi(envOrDefault("REMOTE_USB_LEASE_TTL_SECONDS", "300"))
	if err != nil || ttlSeconds <= 0 {
		return Config{}, fmt.Errorf("invalid REMOTE_USB_LEASE_TTL_SECONDS")
	}

	cfg := Config{
		AttachCommand:  os.Getenv("REMOTE_USB_ATTACH_COMMAND"),
		ClientID:       os.Getenv("REMOTE_USB_CLIENT_ID"),
		ClientName:     envOrDefault("REMOTE_USB_CLIENT_NAME", ""),
		ClientPlatform: envOrDefault("REMOTE_USB_CLIENT_PLATFORM", "macos"),
		DetachCommand:  os.Getenv("REMOTE_USB_DETACH_COMMAND"),
		LeaseTTL:       time.Duration(ttlSeconds) * time.Second,
		ServerURL:      os.Getenv("REMOTE_USB_SERVER_URL"),
		StateDir:       stateDir,
	}

	if cfg.ServerURL == "" {
		return Config{}, fmt.Errorf("REMOTE_USB_SERVER_URL is required")
	}
	if cfg.ClientID == "" {
		return Config{}, fmt.Errorf("REMOTE_USB_CLIENT_ID is required")
	}
	if cfg.AttachCommand == "" {
		return Config{}, fmt.Errorf("REMOTE_USB_ATTACH_COMMAND is required")
	}
	if cfg.DetachCommand == "" {
		return Config{}, fmt.Errorf("REMOTE_USB_DETACH_COMMAND is required")
	}

	if err := os.MkdirAll(cfg.StateDir, 0o755); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
