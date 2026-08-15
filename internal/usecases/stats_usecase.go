package usecases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/insomnia/xbuddy/internal/entities"
	grpcInfra "github.com/insomnia/xbuddy/internal/infrastructure/grpc"
	"github.com/insomnia/xbuddy/internal/repository"
)

// StatsUseCase orchestrates traffic stats queries and persistence.
type StatsUseCase struct {
	trafficRepo repository.TrafficRepository
	xrayClient  grpcInfra.StatsServiceClient
}

// NewStatsUseCase wires the stats use-case.
func NewStatsUseCase(tr repository.TrafficRepository, xc grpcInfra.StatsServiceClient) *StatsUseCase {
	return &StatsUseCase{trafficRepo: tr, xrayClient: xc}
}

// GetUserTraffic queries Xray for a single user's current traffic counters.
func (uc *StatsUseCase) GetUserTraffic(ctx context.Context, email string) (*entities.TrafficSnapshot, error) {
	if uc.xrayClient == nil {
		return nil, fmt.Errorf("xray client not initialized")
	}
	// Xray names: user>>>{email}>>>traffic>>>uplink|downlink
	pattern := fmt.Sprintf("user>>>%s>>>traffic>>>", email)
	stats, err := uc.xrayClient.QueryStats(ctx, pattern, false)
	if err != nil {
		return nil, fmt.Errorf("query xray stats: %w", err)
	}

	snap := &entities.TrafficSnapshot{Email: email, CreatedAt: time.Now()}
	for _, s := range stats {
		if strings.HasSuffix(s.Name, ">>>uplink") {
			snap.Uplink = s.Value
		} else if strings.HasSuffix(s.Name, ">>>downlink") {
			snap.Downlink = s.Value
		}
	}
	snap.Total = snap.Uplink + snap.Downlink
	return snap, nil
}

// GetAllTraffic queries Xray for all users and returns snapshots.
func (uc *StatsUseCase) GetAllTraffic(ctx context.Context) ([]entities.TrafficSnapshot, error) {
	if uc.xrayClient == nil {
		return nil, fmt.Errorf("xray client not initialized")
	}
	stats, err := uc.xrayClient.QueryStats(ctx, "user>>>", false)
	if err != nil {
		return nil, fmt.Errorf("query all stats: %w", err)
	}

	byEmail := make(map[string]*entities.TrafficSnapshot)
	for _, s := range stats {
		// user>>>{email}>>>traffic>>>uplink
		parts := strings.Split(s.Name, ">>>")
		if len(parts) < 4 || parts[0] != "user" {
			continue
		}
		email := parts[1]
		direction := parts[len(parts)-1]

		if byEmail[email] == nil {
			byEmail[email] = &entities.TrafficSnapshot{Email: email, CreatedAt: time.Now()}
		}
		if direction == "uplink" {
			byEmail[email].Uplink = s.Value
		} else if direction == "downlink" {
			byEmail[email].Downlink = s.Value
		}
	}

	var snaps []entities.TrafficSnapshot
	for _, snap := range byEmail {
		snap.Total = snap.Uplink + snap.Downlink
		snaps = append(snaps, *snap)
	}
	return snaps, nil
}

// SaveSnapshots persists traffic snapshots to the database.
func (uc *StatsUseCase) SaveSnapshots(ctx context.Context, snaps []entities.TrafficSnapshot) error {
	for _, s := range snaps {
		if err := uc.trafficRepo.Save(ctx, &s); err != nil {
			return fmt.Errorf("save snapshot for %s: %w", s.Email, err)
		}
	}
	return nil
}
