package telemetry

import "time"

// ETA estimates remaining time from how long recent files took to process
// It does no locking, so callers must guard it (Tracker uses its own mutex)
type ETA struct {
	// perFile is smoothed (exponential moving average) estimate of the
	// wall-clock time it takes to process one whole file. Zero means no file
	// has finished yet, so there is nothing to estimate from
	perFile time.Duration
}

// etaAlpha is the weight given to the newest measurement
// the existing estimate keeps the remaining 1-etaAlpha. Roughly 1/etaAlpha
// recent files dominate the result (about 20 files). Older files gradually
// fade out instead of dropping off
const etaAlpha = 0.05

// FileFinished records how long a completed file took. Call it once after each
// file finishes its work. The first call seeds perFile directly, and subsequent
// calls blend the new duration in
func (e *ETA) FileFinished(took time.Duration) {
	if e.perFile == 0 {
		e.perFile = took
		return
	}

	e.perFile = time.Duration(etaAlpha*float64(took) + (1-etaAlpha)*float64(e.perFile))
}

// FileRemaining estimates how long the running file has left
// The result is never below one second, so a file that runs longer than
// average shows 1s instead of a zero or a negative value. The bool is false
// until a file has finished and seeded the perFile field in ETA
func (e *ETA) FileRemaining(inFile time.Duration) (time.Duration, bool) {
	if e.perFile == 0 {
		return 0, false
	}

	return max(e.perFile-inFile, time.Second), true
}

// Remaining estimates the time left for the whole job
// The bool is false if there is no estimate yet or no files are left
func (e *ETA) Remaining(filesLeft int, inFile time.Duration) (time.Duration, bool) {
	cur, ok := e.FileRemaining(inFile)
	if !ok || filesLeft <= 0 {
		return 0, false
	}

	return time.Duration(filesLeft-1)*e.perFile + cur, true
}
