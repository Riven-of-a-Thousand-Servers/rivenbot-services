package integration

import (
	"context"
	"database/sql"
	"errors"

	"pgcr-processing-service/internal/app"
	"pgcr-processing-service/internal/config"
	"pgcr-processing-service/internal/db"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Represents the moving parts that are needed for a successful run of
// the rivenbot App
type Execution struct {
	pgContainer *postgres.PostgresContainer
	config      *config.Config
	queries     *db.Queries
	app         app.App
}

func New(pgContainer *postgres.PostgresContainer, cfg *config.Config) (*Execution, error) {
	cli := app.NewCli(app.WithConfig(cfg))
	defer cli.Close()

	e := &Execution{
		pgContainer: pgContainer,
		app:         cli,
		config:      cfg,
	}

	return e, nil
}

func (e *Execution) DB(ctx context.Context) (*sql.DB, error) {
	return e.app.DB(ctx)
}

func (e *Execution) App() app.App {
	return e.app
}

func (e *Execution) PostgresContainer() *postgres.PostgresContainer {
	return e.pgContainer
}

func (e *Execution) Close() error {
	var errs []error

	if err := e.app.Close(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}
