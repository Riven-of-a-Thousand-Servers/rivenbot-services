package backfill

import (
	"testing"

	"gotest.tools/v3/assert"
)

func Test_Backfill_RunOnceSucceeds(t *testing.T) {
	ctx := setupTest(t)

	app := env.Backfill()
	err := app.RunOnce(ctx, "./testdata/samples.jsonl.zst")

	// TODO: Actually assert real stuff after the fact
	assert.NilError(t, err)

	db, err := env.App().DB(ctx)
	if err != nil {
		t.Fatalf("unable to connect to postgres testcontainer %v", err)
	}

	rows, err := db.Query("SELECT * FROM instance")
	if err != nil {
		t.Fatalf("unable to query from instance: %v", err)
	}

	defer rows.Close()
}
