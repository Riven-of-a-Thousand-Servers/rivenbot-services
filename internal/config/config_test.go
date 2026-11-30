package config

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestConfigDefault(t *testing.T) {
	var cfg Config
	cfg.Defaults()

	assert.Check(t, cfg.Logging.FileName == logFileName)
	assert.Check(t, cfg.Backfill.Walker.RootDir == "/Volumes/T7 Shield/")
	assert.Check(t, cfg.Backfill.Walker.MaxFiles == 0)
	assert.Check(t, cfg.Backfill.Walker.MaxLines == 0)
	assert.Check(t, cfg.Backfill.Walker.Filepattern == "*.zst")
	assert.Check(t, cfg.Backfill.Processor.Workers == 1)
	assert.Check(t, cfg.Backfill.Processor.ApiKey == "")
}
