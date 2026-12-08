package telemetry

import (
	"math"
	"math/rand/v2"
)

type fakeSnapshotter struct {
	Gauges []Gauge
}

// SnapshotGauges implements [Snapshotter].
func (f *fakeSnapshotter) SnapshotGauges() []GaugeView {
	var views []GaugeView
	for _, g := range f.Gauges {
		views = append(views, g.View())
	}
	return views
}

// SnapshotLogs implements [Snapshotter].
func (f *fakeSnapshotter) SnapshotLogs(n int) []string {
	panic("unimplemented")
}

// SnapshotSummary implements [Snapshotter].
func (f *fakeSnapshotter) SnapshotSummary() Summary {
	panic("unimplemented")
}

// SnapshotTasks implements [Snapshotter].
func (f *fakeSnapshotter) SnapshotTasks() []TaskView {
	panic("unimplemented")
}

var _ Snapshotter = (*fakeSnapshotter)(nil)

func NewFakeSnapshotter() Snapshotter {
	return &fakeSnapshotter{}
}

func RealisticValues(min, max, base float64) GaugeFunc {
	tick := 0
	spike := 0.0
	return func() (gaugeLen int, gaugeCap int) {
		// Used to measure random spikes
		spikeRand := rand.Float64()

		// How long the wave takes from 0 to 2pi
		period := 300.0

		// How high/low will the wave go when sine = 1 and sine = -1
		amplitude := (0.5 * base)
		span := math.Sin(2*math.Pi*float64(tick)/period)*amplitude + float64(base)

		// Add some random gaussian distributed value and only manipulate the stddev
		// sample = rand.NormFloat64() * stddev + mean (We're not using mean here)
		kick := rand.NormFloat64() * 20.4
		spring := 0.1 * (base - span)

		span += kick + spring

		spike *= 0.85
		if rand.Float64() < 0.02 {
			spike += (0.05 + rand.Float64()*0.10) * base
		}
	}
}
