package tuipreview

import (
	"context"

	"pgcr-processing-service/internal/cache"
	"pgcr-processing-service/internal/pubsub"
	"pgcr-processing-service/internal/telemetry"
	ui "pgcr-processing-service/internal/tui"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
	"golang.org/x/sync/errgroup"
)

func NewPreviewCommand() *cobra.Command {
	c := &cobra.Command{
		Use:   "preview",
		Short: "Preview the TUI for several places of the app",
		Long: `This command lets you peer into how the TUI will look like in several
places`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithCancel(cmd.Context())
			fSnapshotter := telemetry.NewFakeSnapshotterCtx(ctx, 3, 100)
			defer fSnapshotter.Close()

			prog := tea.NewProgram(ui.NewModel(fSnapshotter, cancel, true))

			var wg errgroup.Group
			wg.Go(func() error {
				_, err := prog.Run()
				return err
			})

			// Unblock cache-loading phase (for now)
			prog.Send(pubsub.Event[cache.CacheEvent]{
				Type: pubsub.CacheFinished,
			})

			return wg.Wait()
		},
	}

	return c
}
