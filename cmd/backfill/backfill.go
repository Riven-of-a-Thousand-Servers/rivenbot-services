/*
Copyright © 2026 Daniel Villavicencio <dvm3099@pm.me>
*/
package backfill

import (
	"log/slog"
	"os"

	"pgcr-processing-service/internal/app"
	"pgcr-processing-service/internal/cache"

	"github.com/spf13/cobra"
)

func NewCommand(a app.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "backfill",
		Short:        "Process a Destiny 2 PGCR dataset",
		SilenceUsage: true,
	}

	config := a.Config()
	memcache := cache.NewInMemoryCache(config.Backfill.Processor.ApiKey)
	bApp, err := app.NewBackfill(config, memcache)
	if err != nil {
		slog.Error("Error creating backfill", "error", err)
		os.Exit(1)
	}

	cmd.AddCommand(
		newRunCommand(bApp),
		newOnceCommand(bApp))

	return cmd
}
