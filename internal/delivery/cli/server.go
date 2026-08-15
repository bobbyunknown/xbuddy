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

func serverCmd(uc *usecases.InboundUseCase) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Query Xray server state",
	}

	cmd.AddCommand(
		serverInboundsCmd(uc),
	)

	return cmd
}

func serverInboundsCmd(uc *usecases.InboundUseCase) *cobra.Command {
	return &cobra.Command{
		Use:   "inbounds",
		Short: "List configured inbounds from Xray",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			inbounds, err := uc.ListInbounds(ctx)
			if err != nil {
				return err
			}

			if len(inbounds) == 0 {
				color.Yellow("No inbounds found")
				return nil
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "TAG\tPROTOCOL\tPORT")
			for _, in := range inbounds {
				fmt.Fprintf(w, "%s\t%s\t%d\n", in.Tag, in.Protocol, in.Port)
			}
			w.Flush()
			return nil
		},
	}
}
