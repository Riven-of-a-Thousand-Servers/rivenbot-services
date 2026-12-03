package backfill

import (
	"testing"

	"gotest.tools/v3/assert"
)

func Test_Backfill_RunOnceSucceeds(t *testing.T) {
	ctx := setupTest(t)

	app := env.Backfill()
	err := app.RunOnce(ctx, "./testdata/samples.jsonl.zst")
	assert.NilError(t, err)
}
