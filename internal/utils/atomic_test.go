package utils

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"gotest.tools/v3/assert"
)

func TestAtomicFileWrite(t *testing.T) {
	path := "./testdata/to_write.txt"
	data := []byte(`Some content for the file`)

	defer os.Remove(path)

	if err := AtomicFileWrite(path, data, 0o644); err != nil {
		t.Fatalf("not expecting error, got: %v", err)
	}

	stats, err := os.Stat(path)
	if err != nil {
		t.Fatalf("failed to fetch stats for file: %v", err)
	}
	assert.Check(t, stats.Mode() == 0o644)

	dirFs := os.DirFS(filepath.Dir(path))
	matches, err := fs.Glob(dirFs, "*temp*")

	assert.NilError(t, err, "failed to glob-match in directory", err)
	assert.Check(t, len(matches) == 0)
}
