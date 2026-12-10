package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"

	"pgcr-processing-service/internal/cache"
	"pgcr-processing-service/internal/config"
	"pgcr-processing-service/internal/db"
	"pgcr-processing-service/internal/mapper"
	"pgcr-processing-service/internal/pipeline"
	"pgcr-processing-service/internal/publisher"
	"pgcr-processing-service/internal/telemetry"
	"pgcr-processing-service/internal/types/manifest"
	"pgcr-processing-service/internal/walker"
	"pgcr-processing-service/internal/writer"

	"github.com/deahtstroke/chainmorph"
	"golang.org/x/sync/errgroup"
)

type BackfillApp struct {
	config  *config.Config
	tracker *telemetry.Tracker
	mapper  *mapper.PgcrMapper
	cache   cache.ManifestCache[manifest.Entry]

	cleanup []func() error

	noTui          bool
	quarantineFile io.WriteCloser
	logFile        io.WriteCloser
}

var _ Backfill = (*BackfillApp)(nil)

func NewBackfill(cfg *config.Config, memcache cache.ManifestCache[manifest.Entry], tracker *telemetry.Tracker) (*BackfillApp, error) {
	mapper := mapper.New(memcache)

	bApp := &BackfillApp{
		tracker: tracker,
		config:  cfg,
		mapper:  mapper,
		cache:   memcache,
	}

	bApp.cleanup = append(bApp.cleanup, tracker.Close)

	return bApp, nil
}

type RunOnceOptions struct {
	Headless bool
}

func (a *BackfillApp) RunOnce(ctx context.Context, file string, opts RunOnceOptions) error {
	var err error
	quarantineFilepath := filepath.Join(a.config.DataDir, a.config.Backfill.DeadLetter.Filename)
	a.quarantineFile, err = os.OpenFile(quarantineFilepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		slog.Error("failed to open quarantine file", "error", err)
		return err
	}

	a.cleanup = append(a.cleanup, a.quarantineFile.Close)

	conn, err := db.Connect(ctx, a.config.Database.URL)
	if err != nil {
		return err
	}

	a.cleanup = append(a.cleanup, conn.Close)

	queries, err := db.Prepare(ctx, conn)
	if err != nil {
		return err
	}

	a.cleanup = append(a.cleanup, queries.Close)

	var eg *errgroup.Group
	eg, ctx = errgroup.WithContext(ctx)

	dirFilters := []walker.FilterFunc{
		walker.ExcludeHidden,
		walker.ExcludeReserved,
	}

	acc, err := walker.WalkAndAccumulate(
		a.config.Backfill.Walker.RootDir, file, dirFilters...,
	)
	if err != nil {
		slog.Error("failed to accumulate files", "error", err)
		return err
	}

	if len(acc) > 1 {
		slog.Error("Multiple files were matched, once only allows one file to be used at a time", "matches", len(acc), "files", acc)
		return fmt.Errorf("There should only be one file argument")
	}

	a.tracker.SetTotalFiles(len(acc))

	apiKey := a.config.Backfill.Processor.ApiKey
	if apiKey == "" {
		return fmt.Errorf("API key not set for the current config")
	}

	if err := a.cache.Init(ctx, apiKey, manifest.InventoryItemDefinition,
		manifest.ActivityDefinition,
		manifest.DestinationDefinition,
		manifest.EquipmentSlotDefinition,
		manifest.DamageTypeDefinition); err != nil {
		return err
	}

	mapper := mapper.New(a.cache)

	scanPublisher := publisher.NewScanningPublisher(a.tracker, publisher.WithFileAmount(1))
	eg.Go(func() error {
		return scanPublisher.Start(ctx, acc...)
	})

	pgcrWriter := writer.NewPgcrWriter(conn, queries, mapper)

	// Don't need a file index, just read one file
	eg.Go(func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("Panic in worker", slog.Any("panic", r), slog.String("Runtime Stack", string(debug.Stack())))
				err = fmt.Errorf("worker panic: %v", err)
			}
		}()

		return chainmorph.From(pipeline.NewChannelReader(scanPublisher.Out())).
			MapFunc(pipeline.MapRawPgcr).
			If(pipeline.FilterRaids).
			WriteTo(ctx, pgcrWriter)
	})

	if err := eg.Wait(); err != nil {
		return fmt.Errorf("Error while running command for file %s: %v", file, err)
	}

	return nil
}

func (a *BackfillApp) Tracker() *telemetry.Tracker {
	return a.tracker
}

func (a *BackfillApp) Out() io.Writer {
	return os.Stdout
}

func (a *BackfillApp) In() io.Reader {
	return os.Stdin
}

func (a *BackfillApp) Close() error {
	var errs []error
	for _, c := range slices.Backward(a.cleanup) {
		if err := c(); err != nil {
			slog.Error("Error while cleaning up", "error", err)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (a *BackfillApp) DeadLetter() io.WriteCloser {
	return a.quarantineFile
}
