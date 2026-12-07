package telemetry

type fakeSnapshotter struct {
	Gauges []Gauge
}

// SnapshotGauges implements [Snapshotter].
func (f *fakeSnapshotter) SnapshotGauges() []GaugeView {
	return []GaugeView{}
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
