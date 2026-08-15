package grpc

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/insomnia/xbuddy/internal/infrastructure/config"
)

// Client holds a gRPC connection to Xray Commander.
type Client struct {
	conn   *grpc.ClientConn
	addr   string
	tlsCfg *config.TLSConfig
}

// NewClient dials the Xray gRPC endpoint.
func NewClient(addr string, tlsCfg *config.TLSConfig) (*Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var opts []grpc.DialOption
	if tlsCfg != nil && tlsCfg.Enabled {
		cert, err := credentials.NewClientTLSFromFile(tlsCfg.Cert, "")
		if err != nil {
			return nil, fmt.Errorf("load tls cert: %w", err)
		}
		opts = append(opts, grpc.WithTransportCredentials(cert))
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	conn, err := grpc.DialContext(ctx, addr, append(opts, grpc.WithBlock())...)
	if err != nil {
		return nil, fmt.Errorf("dial xray grpc %s: %w", addr, err)
	}

	return &Client{conn: conn, addr: addr, tlsCfg: tlsCfg}, nil
}

// Conn exposes the underlying gRPC connection.
func (c *Client) Conn() *grpc.ClientConn { return c.conn }

// Close closes the gRPC connection.
func (c *Client) Close() error { return c.conn.Close() }
