// Package config loads the backend configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/julienbrunet/mijote/server/internal/probe"
)

// Config holds the runtime settings of the backend.
type Config struct {
	// DatabaseURL is a PostgreSQL connection string (MIJOTE_DATABASE_URL).
	DatabaseURL string
	// ListenAddr is the HTTP listen address (MIJOTE_LISTEN_ADDR).
	ListenAddr string
	// ImageDir is the directory holding recipe thumbnails (MIJOTE_IMAGE_DIR).
	ImageDir string
	// TrustedProxies lists the reverse proxies whose X-Forwarded-* headers are
	// trusted, e.g. "192.168.1.10, 10.0.0.0/8" (MIJOTE_TRUSTED_PROXIES).
	TrustedProxies string
	// Probe holds the scan-blocking thresholds (MIJOTE_PROBE_THRESHOLD,
	// MIJOTE_PROBE_WINDOW_MINUTES, MIJOTE_PROBE_BLOCK_MINUTES,
	// MIJOTE_PROBE_MAX_BLOCK_HOURS).
	Probe probe.Config
}

// Load reads the configuration from the environment and applies defaults.
func Load() (Config, error) {
	c := Config{
		DatabaseURL: os.Getenv("MIJOTE_DATABASE_URL"),
		ListenAddr:  getenv("MIJOTE_LISTEN_ADDR", ":8080"),
		ImageDir:    getenv("MIJOTE_IMAGE_DIR", "/data/images"),

		TrustedProxies: os.Getenv("MIJOTE_TRUSTED_PROXIES"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("MIJOTE_DATABASE_URL is required")
	}
	probeCfg := probe.DefaultConfig()
	for _, f := range []struct {
		key string
		set func(int)
	}{
		{"MIJOTE_PROBE_THRESHOLD", func(n int) { probeCfg.Threshold = n }},
		{"MIJOTE_PROBE_WINDOW_MINUTES", func(n int) { probeCfg.Window = time.Duration(n) * time.Minute }},
		{"MIJOTE_PROBE_BLOCK_MINUTES", func(n int) { probeCfg.Block = time.Duration(n) * time.Minute }},
		{"MIJOTE_PROBE_MAX_BLOCK_HOURS", func(n int) { probeCfg.MaxBlock = time.Duration(n) * time.Hour }},
	} {
		if v := os.Getenv(f.key); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n <= 0 {
				return c, fmt.Errorf("%s must be a positive integer", f.key)
			}
			f.set(n)
		}
	}
	c.Probe = probeCfg
	return c, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
