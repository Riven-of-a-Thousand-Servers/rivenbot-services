package backfill

import (
	"testing"

	"pgcr-processing-service/internal/db"

	"gotest.tools/v3/assert"
)

// samples.jsonl.zst has:
// 1 instance
// 1 player
// 1 character
// 2 weapons
func Test_Backfill_RunOnceSucceeds(t *testing.T) {
	ctx := setupTest(t)

	app := env.Backfill()
	err := app.RunOnce(ctx, "samples.jsonl.zst")
	assert.NilError(t, err)

	conn, err := env.App().DB(ctx)
	assert.NilError(t, err)

	queries := db.New(conn)
	instances, err := queries.ListInstances(ctx)
	assert.NilError(t, err)

	assert.Check(t, len(instances) == 1)

	tracker := env.Backfill().Tracker()
	snap := tracker.SnapshotSummary()
	assert.Equal(t, snap.App.FilesTotal, int32(1))
	assert.Equal(t, snap.App.LinesInserted, int32(1))
	assert.Equal(t, snap.App.LinesRead, int32(1))
}

func Test_Backfill_RunOnceGivesNoErrorsOnRetry(t *testing.T) {
	ctx := setupTest(t)

	app := env.Backfill()

	conn, err := env.App().DB(ctx)
	assert.NilError(t, err)

	err = app.RunOnce(ctx, "samples.jsonl.zst")
	assert.NilError(t, err)

	err = app.RunOnce(ctx, "samples.jsonl.zst")
	assert.NilError(t, err)

	queries := db.New(conn)
	instances, err := queries.ListInstances(ctx)
	assert.NilError(t, err)
	assert.Equal(t, len(instances), 1)

	weapons, err := queries.ListWeapons(ctx)
	assert.NilError(t, err)
	assert.Equal(t, len(weapons), 2)
}

// malformed.jsonl.zst is missing the right quote in the 'isPrivate' property
func Test_Backfill_RunOnceFailsOnMalformedJson(t *testing.T) {
	ctx := setupTest(t)

	app := env.Backfill()
	err := app.RunOnce(ctx, "malformed.jsonl.zst")
	assert.Check(t, err != nil)

	tracker := env.Backfill().Tracker()
	snap := tracker.SnapshotSummary()
	assert.Equal(t, snap.App.FilesTotal, int32(1))
	assert.Equal(t, snap.App.LinesErrored, int32(1))
}

func Test_Backfill_RunOnceMissingFile(t *testing.T) {
	ctx := setupTest(t)

	app := env.Backfill()
	err := app.RunOnce(ctx, "doesnt_exist.jsonl.zst")
	assert.Check(t, err != nil)

	tracker := env.Backfill().Tracker()
	snap := tracker.SnapshotSummary()
	assert.Equal(t, snap.App.FilesTotal, int32(0))
	assert.Equal(t, snap.App.LinesErrored, int32(0))
	assert.Equal(t, snap.App.LinesInserted, int32(0))
	assert.Equal(t, snap.App.LinesSkipped, int32(0))
}

func Test_Backfill_RunOnceSkipsNonRaid(t *testing.T) {
	ctx := setupTest(t)

	app := env.Backfill()
	err := app.RunOnce(ctx, "non_raid.jsonl.zst")
	assert.NilError(t, err)

	tracker := env.Backfill().Tracker()
	snap := tracker.SnapshotSummary()
	assert.Equal(t, snap.App.FilesTotal, int32(1))
	assert.Equal(t, snap.App.LinesErrored, int32(0))
	assert.Equal(t, snap.App.LinesInserted, int32(0))
	assert.Equal(t, snap.App.LinesSkipped, int32(1))
}
