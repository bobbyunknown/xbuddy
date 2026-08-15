package usecases

import (
	"context"
	"fmt"

	"github.com/insomnia/xbuddy/internal/entities"
	grpcInfra "github.com/insomnia/xbuddy/internal/infrastructure/grpc"
	"github.com/insomnia/xbuddy/internal/repository"
)

// InboundUseCase orchestrates inbound metadata sync and queries.
type InboundUseCase struct {
	inboundRepo repository.InboundRepository
	xrayClient  grpcInfra.HandlerServiceClient
}

// NewInboundUseCase wires the inbound use-case.
func NewInboundUseCase(ir repository.InboundRepository, xc grpcInfra.HandlerServiceClient) *InboundUseCase {
	return &InboundUseCase{inboundRepo: ir, xrayClient: xc}
}

// SyncInbounds fetches inbounds from Xray and upserts them to the local DB.
func (uc *InboundUseCase) SyncInbounds(ctx context.Context) error {
	if uc.xrayClient == nil {
		return fmt.Errorf("xray client not initialized")
	}
	infos, err := uc.xrayClient.ListInbounds(ctx)
	if err != nil {
		return fmt.Errorf("list xray inbounds: %w", err)
	}
	for _, info := range infos {
		if err := uc.inboundRepo.CreateOrUpdate(ctx, &info); err != nil {
			return fmt.Errorf("upsert inbound %s: %w", info.Tag, err)
		}
	}
	return nil
}

// ListInbounds always refreshes from Xray when the client is available.
func (uc *InboundUseCase) ListInbounds(ctx context.Context) ([]entities.InboundInfo, error) {
	if uc.xrayClient != nil {
		if err := uc.SyncInbounds(ctx); err != nil {
			// fall through to local cache if xray is temporarily down
			list, lerr := uc.inboundRepo.List(ctx)
			if lerr == nil && len(list) > 0 {
				return list, nil
			}
			return nil, err
		}
	}
	list, err := uc.inboundRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list inbounds: %w", err)
	}
	return list, nil
}
