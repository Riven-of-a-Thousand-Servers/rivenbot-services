package stubs

import (
	"context"
	"fmt"

	"pgcr-processing-service/internal/types/manifest"
)

type StubCache struct {
	cache map[string]manifest.Entry
}

func NewStubCache(entries map[string]manifest.Entry) *StubCache {
	return &StubCache{cache: entries}
}

// Get implements [cache.ManifestCache].
func (s *StubCache) Get(ctx context.Context, hash string, entity manifest.EntityDefinition) (manifest.Entry, error) {
	var zero manifest.Entry
	if entry, ok := s.cache[hash]; ok {
		return entry, nil
	}

	return zero, fmt.Errorf("Entity not found for hash %s", hash)
}

// Init implements [cache.ManifestCache].
func (s *StubCache) Init(context.Context, ...manifest.EntityDefinition) error {
	// Nothing to do here
	return nil
}
