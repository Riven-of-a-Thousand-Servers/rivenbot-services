package backfill

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"testing"

	"pgcr-processing-service/integration"
	"pgcr-processing-service/internal/config"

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

func setupTest(t *testing.T) context.Context {
	t.Helper()

	ctx := context.Background()
	cfg := env.App().Config()
	cfg.DataDir = t.TempDir()

	return ctx
}
