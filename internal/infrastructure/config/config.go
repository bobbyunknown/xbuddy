package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all application configuration.
type Config struct {
	Xray     XrayConfig     `mapstructure:"xray"`
	Database DatabaseConfig `mapstructure:"database"`
	Log      LogConfig      `mapstructure:"log"`
}

// XrayConfig holds gRPC connection settings.
type XrayConfig struct {
	Address string    `mapstructure:"address"`
	TLS     TLSConfig `mapstructure:"tls"`
}

// TLSConfig holds mTLS certificate paths.
type TLSConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Cert    string `mapstructure:"cert"`
	Key     string `mapstructure:"key"`
	CA      string `mapstructure:"ca"`
}

// DatabaseConfig holds persistent storage settings.
type DatabaseConfig struct {
	Path string `mapstructure:"path"`
}

// LogConfig holds logger settings.
type LogConfig struct {
	Level string `mapstructure:"level"`
	File  string `mapstructure:"file"`
}

// Load reads configuration from the given path. If path is empty, defaults are used
// and an attempt is made to load ~/.xbuddy/xbuddy.toml.
func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigType("toml")

	// Defaults
	v.SetDefault("xray.address", "127.0.0.1:10085")
	v.SetDefault("xray.tls.enabled", false)
	v.SetDefault("xray.tls.cert", "")
	v.SetDefault("xray.tls.key", "")
	v.SetDefault("xray.tls.ca", "")
	v.SetDefault("database.path", "~/.xbuddy/xbuddy.db")
	v.SetDefault("log.level", "info")
	v.SetDefault("log.file", "~/.xbuddy/xbuddy.log")

	if path != "" {
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("read config: %w", err)
		}
	} else {
		// Try default location
		home, err := os.UserHomeDir()
		if err == nil {
			defaultPath := filepath.Join(home, ".xbuddy", "xbuddy.toml")
			v.SetConfigFile(defaultPath)
			_ = v.ReadInConfig() // ignore error, defaults are sufficient
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	// Expand ~ to home directory
	cfg.Database.Path = expandTilde(cfg.Database.Path)
	cfg.Log.File = expandTilde(cfg.Log.File)

	return &cfg, nil
}

func expandTilde(p string) string {
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}
