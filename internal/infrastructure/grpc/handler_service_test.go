package grpc

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractProtocolFromType(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"xray.proxy.vless.inbound.Config", "vless"},
		{"xray.proxy.vmess.inbound.Config", "vmess"},
		{"xray.proxy.trojan.inbound.Config", "trojan"},
		{"xray.proxy.shadowsocks.inbound.Config", "shadowsocks"},
		{"some.other.thing", "unknown"},
		{"", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := extractProtocolFromType(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestInferProtocolFromTag(t *testing.T) {
	tests := []struct {
		tag      string
		expected string
	}{
		{"vless-in", "vless"},
		{"vmess-in", "vmess"},
		{"VLESS-WS", "vless"},
		{"trojan-tcp", "trojan"},
		{"shadowsocks-in", "shadowsocks"},
		{"api", "unknown"},
		{"", "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			assert.Equal(t, tt.expected, inferProtocolFromTag(tt.tag))
		})
	}
}
