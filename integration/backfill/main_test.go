package backfill

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"testing"

	"pgcr-processing-service/integration"
	"pgcr-processing-service/integration/stubs"
	"pgcr-processing-service/internal/app"
	"pgcr-processing-service/internal/cache"
	"pgcr-processing-service/internal/config"
	"pgcr-processing-service/internal/telemetry"
	"pgcr-processing-service/internal/types/manifest"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// TODO: Fix the issue of sharing both backfill app and tracker here
// Need to let individual tests create a brand new context each run
// This is the reason why running all integration tests after each
// other makes some of them error out
var env *integration.Execution

func TestMain(t *testing.M) {
	var err error
	ctx := context.Background()
	pgContainer, err := postgres.Run(ctx,
		"postgres:17-alpine",
		postgres.WithDatabase("rivenbot"),
		postgres.WithUsername("root"),
		postgres.WithPassword("password"),
		postgres.BasicWaitStrategies())
	if err != nil {
		slog.Error("Unable to open postgres testcontainer", "error", err)
		panic(err)
	}

	connString, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	cfg := &config.Config{
		Database: config.Database{
			URL: connString,
		},
		Backfill: config.Backfill{
			DeadLetter: config.DeadLetter{
				Filename: "deadletter.log",
			},
			TuiEnabled: false,
			Walker: config.FileWalker{
				MaxLines:    0,
				MaxFiles:    1,
				Filepattern: "*",
				RootDir:     "./testdata/",
			},
			Processor: config.Processor{
				ApiKey:  "some-api-key",
				Workers: 1,
			},
		},
	}

	env, err = integration.New(pgContainer, cfg)
	if err != nil {
		panic(err)
	}

	code := t.Run()

	if err := env.Close(); err != nil {
		slog.Error(fmt.Sprintf("error closing environment: %v", err))
		os.Exit(1)
		return
	}

	os.Exit(code)
}

func setupBackfillTest(t *testing.T) (context.Context, app.Backfill) {
	t.Helper()

	ctx := context.Background()
	cfg := env.App().Config()
	cfg.DataDir = t.TempDir()

	stubCache := createStubCache()
	tracker, err := telemetry.NewTracker()
	if err != nil {
		t.Fatalf("unable to initialize tracker: %v", err)
	}

	bApp, err := app.NewBackfill(cfg, stubCache, tracker)
	if err != nil {
		t.Fatalf("unable to initialize backfill app: %v", err)
	}

	return ctx, bApp
}

func createStubCache() cache.ManifestCache[manifest.Entry] {
	var genericEntry manifest.Entry = manifest.Entry{
		DisplayProperties: manifest.DisplayProperties{
			Description: "",
			Name:        "hello",
			Icon:        "some-path-here",
			HasIcon:     true,
		},
	}

	var genericWeaponEntry manifest.Entry = manifest.Entry{
		DisplayProperties: manifest.DisplayProperties{
			Description: "",
			Name:        "Bad Juju",
			Icon:        "",
			HasIcon:     false,
		},
		EquippingBlock: manifest.EquippingBlock{
			EquipmentSlotTypeHash: 1111111111111,
			AmmoType:              1,
		},
	}

	stubCache := stubs.NewStubCache(map[string]manifest.Entry{
		"1441982566": genericEntry,
		"2271682572": genericEntry,
		"898834093":  genericEntry,
		"2807687156": genericWeaponEntry,
		"2742838700": genericWeaponEntry,
	})

	return stubCache
}
