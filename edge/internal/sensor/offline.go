package sensor

import (
	"errors"
	"fmt"

	"github.com/casablanque-code/smart-manufacturing/edge/internal/fft"
)

// NewOfflineWorker returns the same per-sensor pipeline the Manager runs, for
// a caller that drives it from one goroutine with Ingest: offline evaluation
// of a recording. There are no channels, so nothing is dropped and the result
// does not depend on scheduling; every complete window of the input is
// processed, including the last one.
//
// It validates the configuration instead of panicking deep inside the FFT.
func NewOfflineWorker(cfg SensorConfig) (*SensorWorker, error) {
	switch {
	case cfg.SampleRate <= 0:
		return nil, fmt.Errorf("sensor: sample rate must be positive, got %d", cfg.SampleRate)
	case !fft.IsPowerOfTwo(cfg.FFTWindow) || cfg.FFTWindow < 2:
		return nil, fmt.Errorf("sensor: FFT window must be a power of two, got %d", cfg.FFTWindow)
	case cfg.BaselineWindows <= 0:
		return nil, errors.New("sensor: BaselineWindows must be positive")
	case cfg.SDTFlushEvery <= 0:
		return nil, errors.New("sensor: SDTFlushEvery must be positive")
	}
	return newSensorWorker(cfg), nil
}

// Ingest processes one sample. A window completes after every FFTWindow
// samples; the returned event is non-nil when that window flushed telemetry
// or changed the combined anomaly state. Only for workers made by
// NewOfflineWorker, from a single goroutine.
func (w *SensorWorker) Ingest(s Sample) *WorkerEvent { return w.ingestSample(s) }

// Config returns the worker's configuration.
func (w *SensorWorker) Config() SensorConfig { return w.cfg }
