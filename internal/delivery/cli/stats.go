package cli

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/insomnia/xbuddy/internal/usecases"
)

func statsCmd(uc *usecases.StatsUseCase) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stats",
		Short: "Query traffic statistics from Xray",
	}

	cmd.AddCommand(
		statsUserCmd(uc),
		statsAllCmd(uc),
	)

	return cmd
}

func statsUserCmd(uc *usecases.StatsUseCase) *cobra.Command {
	var email string
	c := &cobra.Command{
		Use:   "user",
		Short: "Get traffic for a specific user",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			snap, err := uc.GetUserTraffic(ctx, email)
			if err != nil {
				return err
			}
			color.Cyan("Traffic for %s", email)
			fmt.Printf("  Uplink:   %d bytes\n", snap.Uplink)
			fmt.Printf("  Downlink: %d bytes\n", snap.Downlink)
			fmt.Printf("  Total:    %d bytes\n", snap.Total)
			return nil
		},
	}
	c.Flags().StringVar(&email, "email", "", "User email (required)")
	c.MarkFlagRequired("email")
	return c
}

func statsAllCmd(uc *usecases.StatsUseCase) *cobra.Command {
	return &cobra.Command{
		Use:   "all",
		Short: "Get traffic for all users",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			snaps, err := uc.GetAllTraffic(ctx)
			if err != nil {
				return err
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "EMAIL\tUPLINK\tDOWNLINK\tTOTAL")
			for _, s := range snaps {
				fmt.Fprintf(w, "%s\t%d\t%d\t%d\n", s.Email, s.Uplink, s.Downlink, s.Total)
			}
			w.Flush()
			return nil
		},
	}
}
