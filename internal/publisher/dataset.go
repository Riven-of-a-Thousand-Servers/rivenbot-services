package publisher

import (
	"bufio"
	"context"
	"errors"
	"log/slog"
	"os"

	"pgcr-processing-service/internal/telemetry"
	"pgcr-processing-service/internal/types/dataset"
	"pgcr-processing-service/internal/walker"

	"github.com/klauspost/compress/zstd"
)

const (
	maxSize      = 1024 * 1024 * 20 // 20 MBs
	linesPerFile = 10_000_000
	gaugeName    = "File Consumer"
	gaugeUnit    = "Lines per File"
)

type ConsumerOpts struct {
	NumFiles int
	NumLines int
}

type PublisherOpt func(*ScanningPublisher)

type ScanningPublisher struct {
	tracker *telemetry.Tracker

	out        chan telemetry.Job[Delivery[dataset.RawContent]]
	unregister func()
	numFiles   int
	numLines   int
}

func WithFileAmount(amt int) PublisherOpt {
	return func(sp *ScanningPublisher) {
		sp.numFiles = amt
	}
}

func WithLineAmount(amt int) PublisherOpt {
	return func(sp *ScanningPublisher) {
		sp.numLines = amt
	}
}

func NewScanningPublisher(
	tracker *telemetry.Tracker,
	opts ...PublisherOpt,
) *ScanningPublisher {
	c := &ScanningPublisher{
		tracker: tracker,
		out:     make(chan telemetry.Job[Delivery[dataset.RawContent]], 2048), // why 2048? Idk tbh
	}

	for _, opt := range opts {
		opt(c)
	}

	c.unregister = c.tracker.RegisterGauge(gaugeName, gaugeUnit, func() (queueLength int, queueCap int) {
		return len(c.out), cap(c.out)
	})

	return c
}

func (c *ScanningPublisher) Out() <-chan telemetry.Job[Delivery[dataset.RawContent]] {
	return c.out
}

func (c *ScanningPublisher) Start(ctx context.Context, entries ...walker.FileEntry) error {
	defer c.unregister()
	defer close(c.out)

	fileCount := 0
	for _, entry := range entries {
		if c.numFiles > 0 && fileCount >= c.numFiles {
			break
		}

		task := c.tracker.AddTask(entry.Filename, linesPerFile)
		if err := c.prepareFile(ctx, entry, task); err != nil {
			if errors.Is(err, context.Canceled) {
				slog.Info("Consumer stopped: context cancelled")
				task.SetFinished()
				return err
			}

			slog.Error("Error scanning file", "path", entry.Path, "error", err)
			task.SetErrored()
			return err
		}

		c.tracker.FileFinished(task) // This allow for calculating the exponentially moving average of the job
		task.SetFinished()
		fileCount++
	}

	return nil
}

func (c *ScanningPublisher) prepareFile(ctx context.Context, entry walker.FileEntry, task *telemetry.Task) error {
	slog.Info("Starting to setup file for consumption", "file", entry.Filename)
	file, err := os.Open(entry.Path)
	if err != nil {
		slog.Error("Failed to open file", "path", entry.Path, "error", err)
		return err
	}

	defer file.Close()

	bufReader := bufio.NewReader(file)
	decoder, err := zstd.NewReader(bufReader)
	if err != nil {
		slog.Error("Error creating zstd reader", "file", entry.Filename, "error", err)
		return err
	}
	defer decoder.Close()

	buf := make([]byte, maxSize)
	scanner := bufio.NewScanner(decoder)
	scanner.Buffer(buf, maxSize)

	if err := c.consumeLines(ctx, scanner, task); err != nil {
		return err
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}

func (c *ScanningPublisher) consumeLines(ctx context.Context, scanner *bufio.Scanner, task *telemetry.Task) error {
	lineCount := 0

ScanLoop:
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			if c.numLines > 0 && lineCount >= c.numLines {
				break ScanLoop
			}

			job := CreateJob(scanner, lineCount, task)

			select {
			case c.out <- job:
			case <-ctx.Done():
				return ctx.Err()
			}

			task.IncrementBytesRead(job.Todo.Payload.Len())
			task.IncrementLinesRead()
		}
		lineCount++
	}
	return nil
}

func CreateJob(scanner *bufio.Scanner, lineCount int, task *telemetry.Task) telemetry.Job[Delivery[dataset.RawContent]] {
	scanned := scanner.Bytes()
	cleanBytes := make([]byte, len(scanned))
	copy(cleanBytes, scanned)
	payload := dataset.RawContent(cleanBytes)
	delivery := NewDelivery(payload)
	delivery.Add(OffsetHeader, lineCount)

	Job := telemetry.Job[Delivery[dataset.RawContent]]{
		Task: task,
		Todo: delivery,
	}
	return Job
}
