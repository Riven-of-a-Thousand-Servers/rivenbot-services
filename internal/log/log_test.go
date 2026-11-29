package log

import (
	"log/slog"
	"testing"

	"gotest.tools/v3/assert"
)

type FakeWriter struct{}

func (w *FakeWriter) Write(p []byte) (n int, err error) {
	return 0, nil
}

func TestSetup(t *testing.T) {
	Setup(&FakeWriter{})
	l := slog.Default()

	_, ok := l.Handler().(*slog.MultiHandler)
	if !ok {
		t.Fatalf("slog's default handler is not multihandler: %T", l.Handler())
	}

	assert.Check(t, Initialized() == true)
}
