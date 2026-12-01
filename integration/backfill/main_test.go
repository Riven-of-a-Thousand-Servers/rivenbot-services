package backfill

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"pgcr-processing-service/integration"
	"pgcr-processing-service/internal/config"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var env *integration.Execution

// TODO: Setup an external server to serve and mock requests to Bungie
func TestMain(t *testing.M) {
	var err error
	ctx := context.Background()
	pgContainer, err := postgres.Run(ctx,
		"postgres:17-alpine",
		postgres.WithDatabase("rivenbot"),
		postgres.WithUsername("root"),
		postgres.WithPassword("password"))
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

	pgContainer.Terminate(ctx)

	os.Exit(code)
}

func setupTest(t *testing.T) context.Context {
	t.Helper()

	ctx := context.Background()
	cfg := env.App().Config()
	cfg.DataDir = t.TempDir()

	return ctx
}
