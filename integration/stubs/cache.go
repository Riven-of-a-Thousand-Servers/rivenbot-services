package stubs

import (
	"context"
	"fmt"

	"pgcr-processing-service/internal/cache"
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
func (s *StubCache) Init(context.Context, string, ...manifest.EntityDefinition) error {
	// Nothing to do here
	return nil
}

func CreateStubCache() cache.ManifestCache[manifest.Entry] {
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

	stubCache := NewStubCache(map[string]manifest.Entry{
		"1441982566": genericEntry,
		"2271682572": genericEntry,
		"898834093":  genericEntry,
		"2807687156": genericWeaponEntry,
		"2742838700": genericWeaponEntry,
	})

	return stubCache
}
