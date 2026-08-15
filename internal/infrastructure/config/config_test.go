package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Defaults(t *testing.T) {
	cfg, err := Load("")
	require.NoError(t, err)

	home := os.Getenv("HOME")
	require.NotEmpty(t, home)

	assert.Equal(t, "127.0.0.1:10085", cfg.Xray.Address)
	assert.False(t, cfg.Xray.TLS.Enabled)
	assert.Equal(t, filepath.Join(home, ".xbuddy", "xbuddy.db"), cfg.Database.Path)
	assert.Equal(t, "info", cfg.Log.Level)
	assert.Equal(t, filepath.Join(home, ".xbuddy", "xbuddy.log"), cfg.Log.File)
}

func TestLoad_FromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "xbuddy.toml")
	content := `
[xray]
address = "192.168.1.1:10085"

[xray.tls]
enabled = true
cert = "/path/to/cert.pem"

[database]
path = "/custom/path.db"

[log]
level = "debug"
file = "/custom/xbuddy.log"
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	cfg, err := Load(path)
	require.NoError(t, err)

	assert.Equal(t, "192.168.1.1:10085", cfg.Xray.Address)
	assert.True(t, cfg.Xray.TLS.Enabled)
	assert.Equal(t, "/path/to/cert.pem", cfg.Xray.TLS.Cert)
	assert.Equal(t, "/custom/path.db", cfg.Database.Path)
	assert.Equal(t, "debug", cfg.Log.Level)
	assert.Equal(t, "/custom/xbuddy.log", cfg.Log.File)
}

func TestLoad_ExpandTilde(t *testing.T) {
	cfg, err := Load("")
	require.NoError(t, err)

	// Paths should expand from ~/.xbuddy/xbuddy.db
	assert.NotContains(t, cfg.Database.Path, "~")
	assert.True(t, strings.Contains(cfg.Database.Path, ".xbuddy"))
}
