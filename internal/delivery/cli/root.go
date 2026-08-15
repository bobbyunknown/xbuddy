package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/insomnia/xbuddy/internal/usecases"
)

// RootCmd returns the root cobra command.
func RootCmd(userUC *usecases.UserUseCase, statsUC *usecases.StatsUseCase, inboundUC *usecases.InboundUseCase) *cobra.Command {
	root := &cobra.Command{
		Use:   "xbuddy",
		Short: "Xray User Manager CLI",
		Long:  "xbuddy manages Xray proxy users via gRPC Commander API.",
	}

	root.AddCommand(
		userCmd(userUC),
		statsCmd(statsUC),
		serverCmd(inboundUC),
	)

	return root
}

// Execute runs the CLI.
func Execute(root *cobra.Command) {
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
