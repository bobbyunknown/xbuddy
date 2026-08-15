package usecases

import (
	"context"
	"fmt"
	"net/mail"
	"time"

	"github.com/google/uuid"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/serial"
	trojan "github.com/xtls/xray-core/proxy/trojan"
	vless "github.com/xtls/xray-core/proxy/vless"
	vmess "github.com/xtls/xray-core/proxy/vmess"

	"github.com/insomnia/xbuddy/internal/entities"
	grpcInfra "github.com/insomnia/xbuddy/internal/infrastructure/grpc"
	"github.com/insomnia/xbuddy/internal/repository"
)

// UserUseCase orchestrates user CRUD with Xray gRPC.
type UserUseCase struct {
	userRepo    repository.UserRepository
	inboundRepo repository.InboundRepository
	xrayClient  grpcInfra.HandlerServiceClient
}

// NewUserUseCase wires the user use-case.
func NewUserUseCase(
	ur repository.UserRepository,
	ir repository.InboundRepository,
	xc grpcInfra.HandlerServiceClient,
) *UserUseCase {
	return &UserUseCase{userRepo: ur, inboundRepo: ir, xrayClient: xc}
}

// AddUserOpts optional fields for AddUser.
type AddUserOpts struct {
	UUID       string
	Level      uint32
	Expiry     *time.Time
	QuotaBytes int64
}

// AddUser validates inputs, builds protocol account, pushes to Xray, persists locally.
func (uc *UserUseCase) AddUser(ctx context.Context, email, inboundTag string, opts AddUserOpts) (*entities.User, error) {
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	if _, err := uc.userRepo.GetByEmail(ctx, email); err == nil {
		return nil, fmt.Errorf("duplicate email: %s", email)
	}
	// Refresh inbound metadata from Xray so protocol is not stale.
	if uc.xrayClient != nil {
		if infos, err := uc.xrayClient.ListInbounds(ctx); err == nil {
			for i := range infos {
				_ = uc.inboundRepo.CreateOrUpdate(ctx, &infos[i])
			}
		}
	}

	inbound, err := uc.inboundRepo.GetByTag(ctx, inboundTag)
	if err != nil {
		return nil, fmt.Errorf("inbound not found: %w", err)
	}

	uid := opts.UUID
	if uid == "" {
		uid = uuid.New().String()
	} else if _, err := uuid.Parse(uid); err != nil {
		return nil, fmt.Errorf("invalid uuid: %w", err)
	}

	// trojan uses password field; reuse uuid string as password when custom not protocol-specific
	secret := uid
	account, err := buildAccount(inbound.Protocol, secret)
	if err != nil {
		return nil, fmt.Errorf("build account: %w", err)
	}

	if uc.xrayClient == nil {
		return nil, fmt.Errorf("xray client not initialized")
	}

	user := &protocol.User{
		Level:   opts.Level,
		Email:   email,
		Account: account,
	}
	if err := uc.xrayClient.AlterInboundAddUser(ctx, inboundTag, user); err != nil {
		return nil, fmt.Errorf("xray add-user: %w", err)
	}

	ent := &entities.User{
		Email:      email,
		UUID:       uid,
		Protocol:   inbound.Protocol,
		InboundTag: inboundTag,
		Level:      opts.Level,
		Expiry:     opts.Expiry,
		QuotaBytes: opts.QuotaBytes,
	}
	if err := uc.userRepo.Create(ctx, ent); err != nil {
		return nil, fmt.Errorf("db create: %w", err)
	}
	return ent, nil
}

// RemoveUser deletes a user from Xray and the local database.
func (uc *UserUseCase) RemoveUser(ctx context.Context, email string) error {
	if uc.xrayClient == nil {
		return fmt.Errorf("xray client not initialized")
	}
	u, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	if err := uc.xrayClient.AlterInboundRemoveUser(ctx, u.InboundTag, email); err != nil {
		return fmt.Errorf("xray remove-user: %w", err)
	}

	if err := uc.userRepo.Delete(ctx, email); err != nil {
		return fmt.Errorf("db delete: %w", err)
	}
	return nil
}

// ListUsers returns all locally-stored users.
func (uc *UserUseCase) ListUsers(ctx context.Context) ([]entities.User, error) {
	return uc.userRepo.List(ctx)
}

// GetUserByEmail returns a single user by email.
func (uc *UserUseCase) GetUserByEmail(ctx context.Context, email string) (*entities.User, error) {
	return uc.userRepo.GetByEmail(ctx, email)
}

// buildAccount creates a protobuf TypedMessage account for the given protocol.
func buildAccount(protoName, id string) (*serial.TypedMessage, error) {
	switch protoName {
	case "vless":
		return serial.ToTypedMessage(&vless.Account{Id: id}), nil
	case "vmess":
		return serial.ToTypedMessage(&vmess.Account{Id: id}), nil
	case "trojan":
		return serial.ToTypedMessage(&trojan.Account{Password: id}), nil
	default:
		return nil, fmt.Errorf("unsupported protocol: %s", protoName)
	}
}
