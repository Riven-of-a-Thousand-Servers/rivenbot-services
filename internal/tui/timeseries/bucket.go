package timeseries

import (
	"math"
	"time"
)

type BucketEntry struct {
	timestamp time.Time
	val       int
}

type DataBucket struct {
	buckerDur time.Time
	values    []BucketEntry
}

type Reducer int32

const (
	Min Reducer = iota + 1
	Max
	Avg
)

func (b *DataBucket) Reduce(r Reducer) int {
	switch r {
	case Min:
		return reduceMin(b.values)
	case Max:
		return reduceMax(b.values)
	case Avg:
		return reduceAvg(b.values)
	default:
		return -1
	}
}

func reduceAvg(entries []BucketEntry) int {
	sum := 0
	for _, e := range entries {
		sum += e.val
	}

	return sum / len(entries)
}

func reduceMax(entries []BucketEntry) int {
	m := math.MinInt
	for _, e := range entries {
		m = max(e.val, m)
	}

	return m
}

func reduceMin(entries []BucketEntry) int {
	m := math.MaxInt
	for _, e := range entries {
		m = min(e.val, m)
	}

	return m
}
