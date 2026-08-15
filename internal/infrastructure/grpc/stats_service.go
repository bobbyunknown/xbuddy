package grpc

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	statsCmd "github.com/xtls/xray-core/app/stats/command"
)

// statsService implements StatsServiceClient.
type statsService struct {
	client statsCmd.StatsServiceClient
}

// NewStatsService creates a StatsServiceClient from an existing gRPC client.
func NewStatsService(client statsCmd.StatsServiceClient) StatsServiceClient {
	return &statsService{client: client}
}

// NewStatsServiceFromConn creates a StatsServiceClient from a raw gRPC connection.
func NewStatsServiceFromConn(conn *grpc.ClientConn) StatsServiceClient {
	return NewStatsService(statsCmd.NewStatsServiceClient(conn))
}

func (s *statsService) QueryStats(ctx context.Context, pattern string, reset bool) ([]*statsCmd.Stat, error) {
	req := &statsCmd.QueryStatsRequest{Pattern: pattern, Reset_: reset}
	resp, err := s.client.QueryStats(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("query-stats: %w", err)
	}
	return resp.Stat, nil
}

func (s *statsService) GetSysStats(ctx context.Context) (*statsCmd.SysStatsResponse, error) {
	resp, err := s.client.GetSysStats(ctx, &statsCmd.SysStatsRequest{})
	if err != nil {
		return nil, fmt.Errorf("get-sys-stats: %w", err)
	}
	return resp, nil
}
