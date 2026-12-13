package tuipreview

import (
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
			snapshotter := telemetry.NewFakeSnapshotter(3, 100)
			defer snapshotter.Close()

			prog := tea.NewProgram(ui.NewModel(snapshotter, nil))

			wg, _ := errgroup.WithContext(cmd.Context())
			wg.Go(func() error {
				_, err := prog.Run()
				return err
			})

			return wg.Wait()
		},
	}

	return c
}
