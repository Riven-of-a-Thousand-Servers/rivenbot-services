package backfill

import (
	"context"
	"testing"

	"gotest.tools/v3/assert"
)

func Test_Backfill_RunOnceSucceeds(t *testing.T) {
	ctx := context.Background()
	app := env.Backfill()

	err := app.RunOnce(ctx, "")
	assert.NilError(t, err)
}
