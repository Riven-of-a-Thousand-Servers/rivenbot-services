package pipeline

import (
	"pgcr-processing-service/internal/telemetry"
	"pgcr-processing-service/internal/types/bungie"
)

const (
	// This is the associated enum value for a raid in the bungie API
	// see: https://bungie-net.github.io/multi/schema_Destiny-HistoricalStats-Definitions-DestinyActivityModeType.html#schema_Destiny-HistoricalStats-Definitions-DestinyActivityModeType
	raidMode = 4
)

func FilterRaids(item telemetry.Job[bungie.PostGameCarnageReport]) bool {
	if item.Todo.ActivityDetails.Mode == raidMode {
		return true
	}

	item.Task.IncrementSkipped()
	return false
}
