/*
Copyright © 2026 Daniel Villavicencio <dvm3099@pm.me>
*/
package backfill

import (
	"log/slog"
	"os"

	"pgcr-processing-service/internal/app"

	"github.com/spf13/cobra"
)

func NewCommand(a app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "backfill",
		Short:        "Process a Destiny 2 PGCR dataset",
		SilenceUsage: true,
	}

	bApp, err := app.NewBackfill(a.GetConfig())
	if err != nil {
		slog.Error("Error creating backfill", "error", err)
		os.Exit(1)
	}
	cmd.AddCommand(
		newRunCommand(bApp),
		newOnceCommand(bApp))

	return cmd
}
