package backfill

import (
	"testing"

	"pgcr-processing-service/internal/app"
	"pgcr-processing-service/internal/db"

	"gotest.tools/v3/assert"
)

// samples.jsonl.zst has:
// 1 instance
// 1 player
// 1 character
// 2 weapons
func Test_Backfill_RunOnceSucceeds(t *testing.T) {
	ctx, b := setupBackfillTest(t)
	defer b.Close()

	err := b.RunOnce(ctx, "samples.jsonl.zst", app.RunOnceOptions{})
	assert.NilError(t, err)

	conn, err := env.App().DB(ctx)
	assert.NilError(t, err)

	queries := db.New(conn)
	instances, err := queries.ListInstances(ctx)
	assert.NilError(t, err)

	assert.Check(t, len(instances) == 1)

	tracker := b.Tracker()
	snap := tracker.SnapshotSummary()
	assert.Equal(t, snap.App.FilesTotal, int32(1))
	assert.Equal(t, snap.App.LinesInserted, int32(1))
	assert.Equal(t, snap.App.LinesRead, int32(1))
}

func Test_Backfill_RunOnceGivesNoErrorsOnRetry(t *testing.T) {
	ctx, bApp := setupBackfillTest(t)
	defer bApp.Close()

	conn, err := env.DB(ctx)
	assert.NilError(t, err)

	err = bApp.RunOnce(ctx, "samples.jsonl.zst", app.RunOnceOptions{})
	assert.NilError(t, err)

	err = bApp.RunOnce(ctx, "samples.jsonl.zst", app.RunOnceOptions{})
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
	ctx, bApp := setupBackfillTest(t)
	defer bApp.Close()

	err := bApp.RunOnce(ctx, "malformed.jsonl.zst", app.RunOnceOptions{})
	assert.Check(t, err != nil)

	tracker := bApp.Tracker()
	snap := tracker.SnapshotSummary()
	assert.Equal(t, snap.App.FilesTotal, int32(1))
	assert.Equal(t, snap.App.LinesErrored, int32(1))
}

func Test_Backfill_RunOnceMissingFile(t *testing.T) {
	ctx, bApp := setupBackfillTest(t)
	defer bApp.Close()

	err := bApp.RunOnce(ctx, "doesnt_exist.jsonl.zst", app.RunOnceOptions{})
	assert.Check(t, err != nil)

	tracker := bApp.Tracker()
	snap := tracker.SnapshotSummary()
	assert.Equal(t, snap.App.FilesTotal, int32(0))
	assert.Equal(t, snap.App.LinesErrored, int32(0))
	assert.Equal(t, snap.App.LinesInserted, int32(0))
	assert.Equal(t, snap.App.LinesSkipped, int32(0))
}

func Test_Backfill_RunOnceSkipsNonRaid(t *testing.T) {
	ctx, bApp := setupBackfillTest(t)
	defer bApp.Close()

	err := bApp.RunOnce(ctx, "non_raid.jsonl.zst", app.RunOnceOptions{})
	assert.NilError(t, err)

	tracker := bApp.Tracker()
	snap := tracker.SnapshotSummary()
	assert.Equal(t, snap.App.FilesTotal, int32(1))
	assert.Equal(t, snap.App.LinesErrored, int32(0))
	assert.Equal(t, snap.App.LinesInserted, int32(0))
	assert.Equal(t, snap.App.LinesSkipped, int32(1))
}
