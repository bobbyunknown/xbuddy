package grpc

import (
	"testing"

	"github.com/insomnia/xbuddy/internal/infrastructure/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient_ConnectionRefused(t *testing.T) {
	// Connect to a port that is very unlikely to be open
	client, err := NewClient("127.0.0.1:1", nil)
	require.Error(t, err)
	assert.Nil(t, client)
	assert.Contains(t, err.Error(), "dial xray grpc")
}

func TestNewClient_TLSWithoutCert(t *testing.T) {
	client, err := NewClient("127.0.0.1:10085", &config.TLSConfig{Enabled: true, Cert: "/nonexistent/cert.pem"})
	require.Error(t, err)
	assert.Nil(t, client)
}
