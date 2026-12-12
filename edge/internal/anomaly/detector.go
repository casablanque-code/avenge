// Package anomaly implements a sliding-window RMS + Z-score anomaly
// detector for vibration signals.
package anomaly

import (
	"math"
	"time"
)

// Config holds detector parameters.
type Config struct {
	SampleRate      int
	WindowSize      int
	BaselineWindows int

	// EnterThreshold: z-score above which a NORMAL window becomes ANOMALY.
	EnterThreshold float64
	// ExitThreshold: z-score below which an ANOMALY window becomes NORMAL.
	// Must be < EnterThreshold to provide hysteresis and avoid flapping
	// when z oscillates around a single threshold.
	ExitThreshold float64

	MinStdDev float64

	// Alpha is the EMA smoothing factor of the baseline update, per window
	// (0 < Alpha <= 1). Zero keeps the historic 0.1.
	Alpha float64

	// Options of ADR-0012; the zero values keep the behaviour before it.

	// SpreadFromDiffs estimates the spread from window-to-window differences
	// instead of from deviations from the (lagging) mean.
	SpreadFromDiffs bool
	// Persist is how many consecutive windows above EnterThreshold an onset
	// needs; 0 or 1 enters at the first.
	Persist int
	// Reference is the kept reference with its drift ratio (off if
	// Reference.Windows == 0).
	Reference ReferenceConfig
}

// DefaultConfig returns production-ready defaults for 1 kHz MPU-6050.
func DefaultConfig() Config {
	return Config{
		SampleRate:      1000,
		WindowSize:      256,
		BaselineWindows: 10,
		EnterThreshold:  3.5,
		ExitThreshold:   2.5,
		MinStdDev:       0.002,
	}
}

// Severity classifies how far the current window is from baseline.
type Severity string

const (
	SeverityNormal   Severity = "normal"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

// Event is emitted when the detector changes state or severity.
// It is self-contained — carries everything needed for storage,
// correlation, replay, or alert routing without additional context.
type Event struct {
	// SensorID identifies which sensor produced this event.
	// Set by the caller (SensorWorker) before storing or publishing.
	SensorID string
	// Timestamp is the wall-clock time of the window that triggered the event.
	Timestamp time.Time
	// T is the sensor-domain time in seconds (from the sample stream).
	T        float64
	Anomaly  bool
	Severity Severity
	// Signal names what drove the anomaly: "rms", "band" or, with a kept
	// reference (ADR-0012), "drift". For a clear it is what drove the anomaly
	// that is now over. Set by the SensorWorker.
	Signal string
	// Band is the frequency band behind a "band" anomaly (empty for "rms").
	Band           string
	RMS            float64
	ZScore         float64
	BaselineMean   float64
	BaselineStdDev float64
}

// Detector is a stateful, incremental anomaly detector.
type Detector struct {
	cfg Config

	windowRMSs []float64
	baseIdx    int

	baselineReady    bool
	baseMean         float64
	baseStdDev       float64
	lastAnomalyState bool
	lastSeverity     Severity
	lastZScore       float64

	diff  spread    // used with SpreadFromDiffs
	above int       // consecutive windows above EnterThreshold (Persist)
	ref   reference // kept reference (Reference)
	drift bool
}

// NewDetector creates a Detector with the given configuration.
func NewDetector(cfg Config) *Detector {
	return &Detector{
		cfg:        cfg,
		windowRMSs: make([]float64, cfg.BaselineWindows),
		ref:        reference{cfg: cfg.Reference},
	}
}

// IngestWindow processes one full window of samples.
// Returns a non-nil Event only when the anomaly state changes.
func (d *Detector) IngestWindow(samples []float64, windowStartT float64) *Event {
	rms := computeRMS(samples)
	d.drift = d.ref.update(rms)

	// Warmup phase: collect initial baseline statistics.
	if !d.baselineReady {
		d.windowRMSs[d.baseIdx] = rms
		d.baseIdx++
		d.diff.warm(rms)
		if d.baseIdx >= d.cfg.BaselineWindows {
			d.baselineReady = true
			d.baseMean, d.baseStdDev = meanStdDev(d.windowRMSs)
			if d.baseStdDev < d.cfg.MinStdDev {
				d.baseStdDev = d.cfg.MinStdDev
			}
			d.diff.finish()
		}
		return nil
	}

	// Detect BEFORE updating baseline.
	std := d.baseStdDev
	if d.cfg.SpreadFromDiffs {
		std = d.diff.std()
	}
	if std < d.cfg.MinStdDev {
		std = d.cfg.MinStdDev
	}
	z := (rms - d.baseMean) / std
	d.lastZScore = z

	// Hysteresis: use a lower exit threshold than enter threshold so that
	// a z-score oscillating near the boundary doesn't cause
	// onset/clear/onset/clear flapping. With Persist, entering needs that
	// many consecutive windows above the enter threshold.
	var isAnomaly bool
	if d.lastAnomalyState {
		isAnomaly = z > d.cfg.ExitThreshold
		d.above = 0
	} else {
		if z > d.cfg.EnterThreshold {
			d.above++
		} else {
			d.above = 0
		}
		isAnomaly = d.above >= max(d.cfg.Persist, 1)
	}

	severity := classifySeverity(z, d.cfg)

	// Update baseline ONLY when not in anomaly state.
	// Freezing the baseline during a fault keeps z-scores meaningful
	// and prevents the detector from silently normalising a degraded machine.
	// With Persist, a window above the threshold that is still being counted
	// does not update it either: otherwise the baseline learns the fault
	// during the very windows meant to confirm it.
	if !isAnomaly && d.above == 0 {
		alpha := d.cfg.Alpha // slower EMA = less drift on gradual fault onset
		if alpha <= 0 {
			alpha = 0.1
		}

		// Compute variance using the OLD mean before updating it.
		// Using the already-updated mean here biases variance downward,
		// which makes the detector progressively less sensitive over time.
		oldMean := d.baseMean
		newMean := (1-alpha)*oldMean + alpha*rms
		variance := (1-alpha)*d.baseStdDev*d.baseStdDev + alpha*(rms-oldMean)*(rms-oldMean)

		d.baseMean = newMean
		d.baseStdDev = math.Sqrt(variance)
		d.diff.update(rms, alpha)
	} else {
		d.diff.observe(rms)
	}

	// Emit event on state OR severity transition.
	if isAnomaly == d.lastAnomalyState && severity == d.lastSeverity {
		return nil
	}
	d.lastAnomalyState = isAnomaly
	d.lastSeverity = severity
	return &Event{
		SensorID:       "", // filled by SensorWorker
		Timestamp:      time.Now(),
		T:              windowStartT,
		Anomaly:        isAnomaly,
		Severity:       severity,
		RMS:            rms,
		ZScore:         z,
		BaselineMean:   d.baseMean,
		BaselineStdDev: d.baseStdDev,
	}
}

// Baseline returns the current baseline mean and standard deviation of the
// window RMS. Both are zero until BaselineReady.
func (d *Detector) Baseline() (mean, stdDev float64) { return d.baseMean, d.baseStdDev }

// State returns the current anomaly state.
func (d *Detector) State() bool { return d.lastAnomalyState }

// Drift reports whether the RMS is in drift against the kept reference
// (always false without Config.Reference).
func (d *Detector) Drift() bool { return d.drift }

// DriftRatio is the smoothed RMS over the kept reference (0 before the
// reference is learned or without one).
func (d *Detector) DriftRatio() float64 { return d.ref.ratio() }

// Severity returns the current severity level.
func (d *Detector) Severity() Severity { return d.lastSeverity }

// LastZScore returns the z-score computed for the most recent window,
// regardless of whether that window triggered a state transition.
// scoring.Combine needs this on every window, not just on transitions —
// Event (returned only on transitions) was the only other place this
// value was exposed before.
//
// Returns 0 during the baseline warmup phase (BaselineReady() == false),
// since no meaningful z-score exists yet without a baseline to compare
// against.
func (d *Detector) LastZScore() float64 { return d.lastZScore }

// BaselineReady reports whether warmup is complete.
func (d *Detector) BaselineReady() bool { return d.baselineReady }

// classifySeverity maps a z-score to a coarse severity bucket using the
// configured thresholds:
//
//	z <= ExitThreshold          -> normal
//	ExitThreshold < z <= Enter  -> warning
//	z > EnterThreshold          -> critical
func classifySeverity(z float64, cfg Config) Severity {
	switch {
	case z > cfg.EnterThreshold:
		return SeverityCritical
	case z > cfg.ExitThreshold:
		return SeverityWarning
	default:
		return SeverityNormal
	}
}

func computeRMS(samples []float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range samples {
		sum += v * v
	}
	return math.Sqrt(sum / float64(len(samples)))
}

func meanStdDev(xs []float64) (mean, std float64) {
	if len(xs) == 0 {
		return 0, 0
	}
	for _, x := range xs {
		mean += x
	}
	mean /= float64(len(xs))
	for _, x := range xs {
		d := x - mean
		std += d * d
	}
	std = math.Sqrt(std / float64(len(xs)))
	return
}
