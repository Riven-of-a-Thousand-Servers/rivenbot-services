package telemetry

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"pgcr-processing-service/internal/log"
)

type fakeSnapshotter struct {
	startedAt time.Time
	gauges    []Gauge
	current   *Task
	tasks     []*Task
	eta       *ETA
	ringBuf   *log.Ring[string]

	cancelFunc     context.CancelFunc
	readThroughput float64
	filesTotal     int
	filesDone      int
	linesRead      int
	linesInserted  int
	linesSkipped   int
	linesErrored   int
}

var _ Snapshotter = (*fakeSnapshotter)(nil)

var mockLogs = []string{
	"[INFO]  2026-12-12T16:01:02Z subsystem=flux-capacitor status=nominal temp=42.8C",
	"[DEBUG] 2026-12-12T16:01:04Z reticulating splines... 100% complete (14ms)",
	"[WARN]  2026-12-12T16:01:07Z cache_miss key=user_session_99482a fallback=disk",
	"[INFO]  2026-12-12T16:01:11Z worker-04 picked up job_id=8f92c1b0 queue=default",
	"[TRACE] 2026-12-12T16:01:13Z handshake ACK from 10.240.12.88:5432 (rtt=1.2ms)",
	"[ERROR] 2026-12-12T16:01:15Z failed to frobnicate widget: EOF on pipe 0x04",
	"[INFO]  2026-12-12T16:01:19Z garbage collection freed 128MB in 3.4ms",
	"[DEBUG] 2026-12-12T16:01:22Z packet_rx bytes=4096 checksum=0xDEADBEEF valid=true",
	"[WARN]  2026-12-12T16:01:26Z high latency detected on shard-02 (210ms > 150ms)",
	"[INFO]  2026-12-12T16:01:29Z healthcheck passed: all 12 microservices responding",
	"[TRACE] 2026-12-12T16:01:31Z mutex lock acquired by goroutine 419 (held 42µs)",
	"[INFO]  2026-12-12T16:01:35Z sync completed: 842 records upserted, 0 skipped",
	"[ERROR] 2026-12-12T16:01:38Z timeout waiting for quantum-entangler after 5000ms",
	"[INFO]  2026-12-12T16:01:41Z retrying connection to upstream-proxy (attempt 1/3)",
	"[DEBUG] 2026-12-12T16:01:44Z buffer flush triggered: threshold 80% reached",
}

func NewFakeSnapshotterCtx(ctx context.Context, numGauges, numTasks int) *fakeSnapshotter {
	ctx, cancel := context.WithCancel(ctx)
	startedAt := time.Now()
	var gauges []Gauge
	for n := range numGauges {
		gauges = append(gauges, Gauge{
			id:        n,
			name:      "gauge " + fmt.Sprintf("%c", n),
			unit:      "unit/s",
			gaugeFunc: RealisticValues(200.0, 1000.0, 450.0),
		})
	}

	f := &fakeSnapshotter{
		ringBuf:    log.NewRing[string](100),
		gauges:     gauges,
		cancelFunc: cancel,
		startedAt:  startedAt,
		filesTotal: numTasks,
		tasks:      make([]*Task, 0, numTasks),
		eta:        &ETA{},
	}

	go f.simulateLogs(ctx)
	go f.simulateTasks(ctx)

	return f
}

func (f *fakeSnapshotter) SnapshotGauges() []GaugeView {
	var views []GaugeView
	for _, g := range f.gauges {
		views = append(views, g.View())
	}
	return views
}

func (f *fakeSnapshotter) SnapshotLogs(n int) []string {
	return f.ringBuf.Last(n)
}

// SnapshotSummary implements [Snapshotter].
func (f *fakeSnapshotter) SnapshotSummary() Summary {
	f.linesRead += rand.IntN(50)
	f.linesInserted += rand.IntN(19)
	f.linesSkipped += rand.IntN(100)

	if math.Abs(rand.NormFloat64()) > 2.0 {
		f.linesErrored += 1
	}

	remaining, remainingValid := f.eta.Remaining(f.filesTotal-f.filesDone, time.Since(f.current.StartedAt))
	currRemaining, currRemainingValid := f.eta.FileRemaining(time.Since(f.current.StartedAt))

	return Summary{
		App: AppStats{
			FileRemaining: Estimate{
				D:     currRemaining,
				Known: currRemainingValid,
			},
			Remaining: Estimate{
				D:     remaining,
				Known: remainingValid,
			},

			Current:        f.current.View(),
			Elapsed:        time.Since(f.startedAt),
			ReadThroughput: rand.Float64(),
			FilesDone:      int64(f.filesDone),
			FilesTotal:     int32(cap(f.tasks)),
			LinesRead:      int64(f.linesRead),
			LinesInserted:  int64(f.linesInserted),
			LinesSkipped:   int64(f.linesSkipped),
			LinesErrored:   int64(f.linesErrored),
		},
	}
}

// Gets all tasks that don't have an associated end time
func (f *fakeSnapshotter) SnapshotRecentTasks() []TaskView {
	var taskViews []TaskView
	for _, t := range f.tasks {
		if !t.FinishedAt.IsZero() {
			taskViews = append(taskViews, t.View())
		}
	}

	return taskViews
}

func (f *fakeSnapshotter) simulateLogs(ctx context.Context) {
	for {
		timer := time.NewTimer(randomDuration())
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			f.ringBuf.Push(mockLogs[rand.IntN(len(mockLogs))])
			timer.Reset(randomDuration())
		}
	}
}

func (f *fakeSnapshotter) simulateTasks(ctx context.Context) {
	var count int
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			if len(f.tasks) >= cap(f.tasks) {
				return
			}

			if f.current == nil || !f.current.FinishedAt.IsZero() {
				count++

				f.current = &Task{
					Filename:   fmt.Sprintf("File %d.jsonl.zst", count+1),
					StartedAt:  time.Now(),
					LinesTotal: 10_000_000,
				}
				f.current.State.Store(int32(2))
				f.tasks = append(f.tasks, f.current)
			}

			t := f.current

			step := min(50_000+rand.IntN(50_000), t.LinesTotal-int(t.LinesRead.Load()))

			ins := step * 70 / 100
			skip := step * 29 / 100
			t.LinesRead.Add(int32(step))
			t.Inserted.Add(int32(ins))
			t.Skipped.Add(int32(skip))
			t.Errored.Add(int32(step - ins - skip))
			t.BytesRead.Add(int64(step) * 100)

			if int(t.LinesRead.Load()) >= t.LinesTotal {

				t.State.Store(int32(4))
				t.FinishedAt = time.Now()

				f.eta.FileFinished(time.Since(t.StartedAt))
				f.filesDone++
			}
		}
	}
}

func (f *fakeSnapshotter) Close() error {
	if f.cancelFunc != nil {
		f.cancelFunc()
	}
	return nil
}

func RealisticValues(min, max, base float64) GaugeFunc {
	const period = 300.0
	amplitude := (0.5 * base)
	rangeSize := max - min

	var (
		tick  int
		value = base
		spike float64
	)

	return func() (gaugeLen int, gaugeCap int) {
		tick++

		// How high/low will the wave go when sine = 1 and sine = -1
		target := math.Sin(2*math.Pi*float64(tick)/period)*amplitude + base

		// Add some random gaussian distributed value and only manipulate the stddev
		// sample = rand.NormFloat64() * stddev + mean (We're not using mean here)
		spring := 0.1 * (target - value)
		kick := rand.NormFloat64() * 0.1 * rangeSize
		value += spring + kick

		spike *= 0.85
		if rand.Float64() < 0.02 {
			spike += (0.05 + rand.Float64()*0.10) * base
		}

		value += kick + spring

		v := math.Max(min, math.Min(max, value+spike))
		return int(v), int(max)
	}
}

func randomDuration() time.Duration {
	seconds := 1 + rand.IntN(4)
	return time.Duration(seconds) * time.Second
}
