package ui

import (
	"pgcr-processing-service/internal/cache"
	"pgcr-processing-service/internal/pubsub"
	"pgcr-processing-service/internal/types/manifest"
)

var (
	currentIdx  int                         = -1
	cacheEvents []pubsub.Event[cache.Event] = []pubsub.Event[cache.Event]{
		{
			Type: pubsub.CacheStarted,
		},
		{
			Type: pubsub.CacheLoading,
			Payload: cache.Event{
				CurrentDefinition: manifest.ActivityDefinition,
				Size:              102,
			},
		},
		{
			Type: pubsub.CacheLoading,
			Payload: cache.Event{
				CurrentDefinition: manifest.DamageTypeDefinition,
				Size:              6,
			},
		},
		{
			Type: pubsub.CacheFinished,
		},
	}
)

func GetNext() pubsub.Event[cache.Event] {
	currentIdx++
	curr := cacheEvents[currentIdx]
	currentIdx = min(len(cacheEvents)-1, currentIdx)
	return curr
}

func GetPrevious() pubsub.Event[cache.Event] {
	currentIdx--
	currentIdx = max(0, currentIdx)
	return cacheEvents[currentIdx]
}
