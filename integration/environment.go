package integration

import (
	"pgcr-processing-service/integration/stubs"
	"pgcr-processing-service/internal/app"
	"pgcr-processing-service/internal/config"
	"pgcr-processing-service/internal/types/manifest"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Represents the moving parts that are needed for a successful run of
// the rivenbot App
type Execution struct {
	pgContainer *postgres.PostgresContainer
	config      *config.Config
	backfill    app.Backfill
	app         app.App
}

func New(pgContainer *postgres.PostgresContainer, cfg *config.Config) (*Execution, error) {
	cli := app.NewCli(app.WithConfig(cfg))

	// TODO: This cache needs to be mocked now or stubbed at least
	stubCache := stubs.NewStubCache(map[string]manifest.Entry{})
	bApp, err := app.NewBackfill(cfg, stubCache)
	if err != nil {
		return nil, err
	}

	e := &Execution{
		pgContainer: pgContainer,
		app:         cli,
		config:      cfg,
		backfill:    bApp,
	}

	return e, nil
}

func (e *Execution) App() app.App {
	return e.app
}

func (e *Execution) PostgresContainer() *postgres.PostgresContainer {
	return e.pgContainer
}

func (e *Execution) Backfill() app.Backfill {
	return e.backfill
}
