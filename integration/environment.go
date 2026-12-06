package integration

import (
	"errors"
	"fmt"

	"pgcr-processing-service/integration/stubs"
	"pgcr-processing-service/internal/app"
	"pgcr-processing-service/internal/config"
	"pgcr-processing-service/internal/db"
	"pgcr-processing-service/internal/telemetry"
	"pgcr-processing-service/internal/types/manifest"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// Represents the moving parts that are needed for a successful run of
// the rivenbot App
type Execution struct {
	pgContainer *postgres.PostgresContainer
	config      *config.Config
	queries     *db.Queries
	backfill    app.Backfill
	app         app.App
}

func New(pgContainer *postgres.PostgresContainer, cfg *config.Config) (*Execution, error) {
	cli := app.NewCli(app.WithConfig(cfg))
	defer cli.Close()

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

	tracker, err := telemetry.NewTracker()
	if err != nil {
		return nil, fmt.Errorf("unable to instantiate tracker: %v", err)
	}

	bApp, err := app.NewBackfill(cfg, stubCache, tracker)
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

func (e *Execution) Close() error {
	var errs []error

	if err := e.backfill.Close(); err != nil {
		errs = append(errs, err)
	}

	if err := e.app.Close(); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}
