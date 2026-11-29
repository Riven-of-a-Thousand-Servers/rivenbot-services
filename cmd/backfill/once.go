package backfill

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"pgcr-processing-service/internal/app"
	"pgcr-processing-service/internal/config"

	"github.com/spf13/cobra"
)

func newOnceCommand(b app.Backfill) *cobra.Command {
	cmd := &cobra.Command{
		Use:               "once [OPTIONS] [FILE]",
		Short:             "Process a single dataset file for backfilling",
		Args:              cobra.ExactArgs(1),
		SilenceUsage:      true,
		ValidArgsFunction: completeDatasetFiles,
		RunE: func(cmd *cobra.Command, args []string) error {
			file := args[0]
			if file == "" {
				return fmt.Errorf("Argument must be an existing file")
			}

			return b.RunOnce(cmd.Context(), file)
		},
	}

	return cmd
}

func completeDatasetFiles(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	config, err := config.Load()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	rootDir := config.Backfill.Walker.RootDir
	if config.Backfill.Walker.RootDir == "" {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var matches []string
	filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".jsonl.zst") {
			return nil
		}

		rel, _ := filepath.Rel(rootDir, path)
		if strings.HasPrefix(rel, toComplete) {
			matches = append(matches, rel)
		}

		return nil
	})

	return matches, cobra.ShellCompDirectiveNoFileComp
}
