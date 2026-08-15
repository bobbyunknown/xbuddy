package grpc

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/grpc"
	appproxyman "github.com/xtls/xray-core/app/proxyman"
	proxyman "github.com/xtls/xray-core/app/proxyman/command"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/serial"

	"github.com/insomnia/xbuddy/internal/entities"
)

// handlerService implements HandlerServiceClient.
type handlerService struct {
	client proxyman.HandlerServiceClient
}

// NewHandlerService creates a HandlerServiceClient from an existing gRPC client.
func NewHandlerService(client proxyman.HandlerServiceClient) HandlerServiceClient {
	return &handlerService{client: client}
}

// NewHandlerServiceFromConn creates a HandlerServiceClient from a raw gRPC connection.
func NewHandlerServiceFromConn(conn *grpc.ClientConn) HandlerServiceClient {
	return NewHandlerService(proxyman.NewHandlerServiceClient(conn))
}

func (h *handlerService) AlterInboundAddUser(ctx context.Context, tag string, user *protocol.User) error {
	op := &proxyman.AddUserOperation{User: user}
	tm := serial.ToTypedMessage(op)
	if tm == nil {
		return fmt.Errorf("serialize add-user op returned nil")
	}
	req := &proxyman.AlterInboundRequest{Tag: tag, Operation: tm}
	if _, err := h.client.AlterInbound(ctx, req); err != nil {
		return fmt.Errorf("alter-inbound add-user: %w", err)
	}
	return nil
}

func (h *handlerService) AlterInboundRemoveUser(ctx context.Context, tag, email string) error {
	op := &proxyman.RemoveUserOperation{Email: email}
	tm := serial.ToTypedMessage(op)
	if tm == nil {
		return fmt.Errorf("serialize remove-user op returned nil")
	}
	req := &proxyman.AlterInboundRequest{Tag: tag, Operation: tm}
	if _, err := h.client.AlterInbound(ctx, req); err != nil {
		return fmt.Errorf("alter-inbound remove-user: %w", err)
	}
	return nil
}

func (h *handlerService) ListInbounds(ctx context.Context) ([]entities.InboundInfo, error) {
	resp, err := h.client.ListInbounds(ctx, &proxyman.ListInboundsRequest{})
	if err != nil {
		return nil, fmt.Errorf("list-inbounds: %w", err)
	}

	var infos []entities.InboundInfo
	for _, inb := range resp.Inbounds {
		info := entities.InboundInfo{
			Tag: inb.Tag,
		}
		// Protocol lives in ProxySettings (vless/vmess/...), not ReceiverSettings.
		if inb.ProxySettings != nil {
			info.Protocol = extractProtocolFromType(inb.ProxySettings.Type)
		}
		if (info.Protocol == "unknown" || info.Protocol == "") && inb.ReceiverSettings != nil {
			info.Protocol = extractProtocolFromType(inb.ReceiverSettings.Type)
		}
		if info.Protocol == "unknown" || info.Protocol == "" {
			info.Protocol = inferProtocolFromTag(inb.Tag)
		}
		info.Port = extractPort(inb.ReceiverSettings)
		infos = append(infos, info)
	}
	return infos, nil
}

func extractPort(rs *serial.TypedMessage) uint32 {
	if rs == nil {
		return 0
	}
	inst, err := rs.GetInstance()
	if err != nil || inst == nil {
		return 0
	}
	rc, ok := inst.(*appproxyman.ReceiverConfig)
	if !ok || rc == nil {
		return 0
	}
	pl := rc.GetPortList()
	if pl == nil {
		return 0
	}
	ranges := pl.GetRange()
	if len(ranges) == 0 || ranges[0] == nil {
		return 0
	}
	return ranges[0].GetFrom()
}

func (h *handlerService) GetInboundUsers(ctx context.Context, tag string) ([]*protocol.User, error) {
	resp, err := h.client.GetInboundUsers(ctx, &proxyman.GetInboundUserRequest{Tag: tag})
	if err != nil {
		return nil, fmt.Errorf("get-inbound-users: %w", err)
	}
	return resp.Users, nil
}

// extractProtocolFromType parses a protobuf type URL like "xray.proxy.vless.inbound.Config"
// and extracts the protocol name (e.g., "vless").
func extractProtocolFromType(typeURL string) string {
	parts := strings.Split(typeURL, ".")
	for i, p := range parts {
		if p == "proxy" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return "unknown"
}

// inferProtocolFromTag maps common inbound tag names to protocol.
// ponytail: tag heuristic only; ProxySettings type is preferred above.
func inferProtocolFromTag(tag string) string {
	t := strings.ToLower(tag)
	for _, p := range []string{"vless", "vmess", "trojan", "shadowsocks", "socks", "http", "dokodemo"} {
		if strings.Contains(t, p) {
			if p == "dokodemo" {
				return "dokodemo-door"
			}
			return p
		}
	}
	return "unknown"
}
