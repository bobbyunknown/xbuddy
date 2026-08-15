package main

import (
	"fmt"
	"os"

	"github.com/sirupsen/logrus"

	"github.com/insomnia/xbuddy/internal/delivery/cli"
	"github.com/insomnia/xbuddy/internal/infrastructure/config"
	"github.com/insomnia/xbuddy/internal/infrastructure/grpc"
	"github.com/insomnia/xbuddy/internal/infrastructure/persistence/gorm"
	"github.com/insomnia/xbuddy/internal/usecases"
)

func main() {
	cfg, err := config.Load("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	logger := logrus.New()
	lvl, err := logrus.ParseLevel(cfg.Log.Level)
	if err != nil {
		lvl = logrus.InfoLevel
	}
	logger.SetLevel(lvl)

	db, err := gorm.OpenDB(cfg.Database.Path)
	if err != nil {
		logger.Fatalf("database error: %v", err)
	}

	// Repositories
	userRepo := gorm.NewUserRepository(db)
	trafficRepo := gorm.NewTrafficRepository(db)
	inboundRepo := gorm.NewInboundRepository(db)

	// gRPC client (lazy connection)
	var handlerClient grpc.HandlerServiceClient
	var statsClient grpc.StatsServiceClient

	if cfg.Xray.Address != "" {
		conn, err := grpc.NewClient(cfg.Xray.Address, &cfg.Xray.TLS)
		if err != nil {
			logger.Warnf("xray grpc unreachable: %v", err)
		} else {
			defer conn.Close()
			handlerClient = grpc.NewHandlerServiceFromConn(conn.Conn())
			statsClient = grpc.NewStatsServiceFromConn(conn.Conn())
		}
	}

	// Usecases
	userUC := usecases.NewUserUseCase(userRepo, inboundRepo, handlerClient)
	statsUC := usecases.NewStatsUseCase(trafficRepo, statsClient)
	inboundUC := usecases.NewInboundUseCase(inboundRepo, handlerClient)

	// Launch CLI
	root := cli.RootCmd(userUC, statsUC, inboundUC)
	cli.Execute(root)
}
