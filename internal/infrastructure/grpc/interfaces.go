package grpc

import (
	"context"

	stats "github.com/xtls/xray-core/app/stats/command"
	"github.com/xtls/xray-core/common/protocol"

	"github.com/insomnia/xbuddy/internal/entities"
)

// HandlerServiceClient wraps Xray HandlerService RPCs.
type HandlerServiceClient interface {
	AlterInboundAddUser(ctx context.Context, tag string, user *protocol.User) error
	AlterInboundRemoveUser(ctx context.Context, tag, email string) error
	ListInbounds(ctx context.Context) ([]entities.InboundInfo, error)
	GetInboundUsers(ctx context.Context, tag string) ([]*protocol.User, error)
}

// StatsServiceClient wraps Xray StatsService RPCs.
// Uses QueryStats with patterns instead of GetUsersStats for version compatibility.
type StatsServiceClient interface {
	QueryStats(ctx context.Context, pattern string, reset bool) ([]*stats.Stat, error)
	GetSysStats(ctx context.Context) (*stats.SysStatsResponse, error)
}
