package cli

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"

	"github.com/insomnia/xbuddy/internal/usecases"
)

func userCmd(uc *usecases.UserUseCase) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user",
		Short: "Manage Xray users",
	}

	cmd.AddCommand(
		userAddCmd(uc),
		userListCmd(uc),
		userDeleteCmd(uc),
		userInfoCmd(uc),
	)

	return cmd
}

func userAddCmd(uc *usecases.UserUseCase) *cobra.Command {
	var email, inboundTag, uid, expiry string
	var level uint32
	var quota int64

	c := &cobra.Command{
		Use:   "add",
		Short: "Add a new user to Xray",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			opts := usecases.AddUserOpts{UUID: uid, Level: level, QuotaBytes: quota}
			if expiry != "" {
				t, err := time.Parse(time.DateOnly, expiry)
				if err != nil {
					return fmt.Errorf("invalid --expiry (want YYYY-MM-DD): %w", err)
				}
				opts.Expiry = &t
			}
			user, err := uc.AddUser(ctx, email, inboundTag, opts)
			if err != nil {
				return err
			}
			color.Green("User added successfully")
			fmt.Printf("  Email:      %s\n", user.Email)
			fmt.Printf("  UUID:       %s\n", user.UUID)
			fmt.Printf("  Protocol:   %s\n", user.Protocol)
			fmt.Printf("  Inbound:    %s\n", user.InboundTag)
			if user.Expiry != nil {
				fmt.Printf("  Expiry:     %s\n", user.Expiry.Format(time.DateOnly))
			}
			if user.QuotaBytes > 0 {
				fmt.Printf("  Quota:      %d bytes\n", user.QuotaBytes)
			}
			return nil
		},
	}

	c.Flags().StringVar(&email, "email", "", "User email (required)")
	c.Flags().StringVar(&inboundTag, "inbound", "", "Inbound tag (required)")
	c.Flags().StringVar(&uid, "uuid", "", "Custom UUID (optional, auto-generated if empty)")
	c.Flags().Uint32Var(&level, "level", 0, "User level")
	c.Flags().StringVar(&expiry, "expiry", "", "Expiry date YYYY-MM-DD (optional)")
	c.Flags().Int64Var(&quota, "quota", 0, "Quota bytes (0=unlimited)")
	c.MarkFlagRequired("email")
	c.MarkFlagRequired("inbound")

	return c
}

func userListCmd(uc *usecases.UserUseCase) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all users",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			users, err := uc.ListUsers(ctx)
			if err != nil {
				return err
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "EMAIL\tPROTOCOL\tINBOUND\tUUID\tEXPIRY\tQUOTA")
			for _, u := range users {
				expiry := "-"
				if u.Expiry != nil {
					expiry = u.Expiry.Format(time.DateOnly)
				}
				quota := "unlimited"
				if u.QuotaBytes > 0 {
					quota = fmt.Sprintf("%d MB", u.QuotaBytes/1024/1024)
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", u.Email, u.Protocol, u.InboundTag, u.UUID, expiry, quota)
			}
			w.Flush()
			return nil
		},
	}
}

func userDeleteCmd(uc *usecases.UserUseCase) *cobra.Command {
	var email string
	c := &cobra.Command{
		Use:   "delete",
		Short: "Delete a user",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			if err := uc.RemoveUser(ctx, email); err != nil {
				return err
			}
			color.Yellow("User %s deleted", email)
			return nil
		},
	}
	c.Flags().StringVar(&email, "email", "", "User email (required)")
	c.MarkFlagRequired("email")
	return c
}

func userInfoCmd(uc *usecases.UserUseCase) *cobra.Command {
	var email string
	c := &cobra.Command{
		Use:   "info",
		Short: "Show user details",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			user, err := uc.GetUserByEmail(ctx, email)
			if err != nil {
				return err
			}
			fmt.Printf("Email:      %s\n", user.Email)
			fmt.Printf("UUID:       %s\n", user.UUID)
			fmt.Printf("Protocol:   %s\n", user.Protocol)
			fmt.Printf("Inbound:    %s\n", user.InboundTag)
			fmt.Printf("Level:      %d\n", user.Level)
			if user.Expiry != nil {
				fmt.Printf("Expiry:     %s\n", user.Expiry.Format(time.DateOnly))
			}
			if user.QuotaBytes > 0 {
				fmt.Printf("Quota:      %d bytes\n", user.QuotaBytes)
			}
			return nil
		},
	}
	c.Flags().StringVar(&email, "email", "", "User email (required)")
	c.MarkFlagRequired("email")
	return c
}
