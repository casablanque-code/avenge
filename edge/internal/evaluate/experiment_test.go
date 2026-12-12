//go:build !race

package evaluate

import (
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"testing"

	"github.com/casablanque-code/smart-manufacturing/edge/internal/anomaly"
	"github.com/casablanque-code/smart-manufacturing/edge/internal/profile"
	"github.com/casablanque-code/smart-manufacturing/edge/internal/sensor"
)

// TestExperimentGradualFault is the harness of experiment E-010
// (docs/experiments/E-010-gradual-fault.md). It prints a table; it asserts
// nothing, because it measures. Skipped unless asked for:
//
//	AVENGE_EXPERIMENT=gradual-fault go test -count=1 -run TestExperimentGradualFault -v ./internal/evaluate
func TestExperimentGradualFault(t *testing.T) {
	if os.Getenv("AVENGE_EXPERIMENT") != "gradual-fault" {
		t.Skip("experiment harness; set AVENGE_EXPERIMENT=gradual-fault to run")
	}
	const rate = 1600
	res, err := profile.Resolve(profile.Settings{Profile: "vibration", SensorID: "e010", SampleRate: rate})
	if err != nil {
		t.Fatal(err)
	}
	cfg := res.Sensor

	type scenario struct {
		name    string
		kind    string  // "shaft" or "tone"
		ramp    float64 // seconds; 0 is a step
		gravity float64 // g on the axis
	}
	var scenarios []scenario
	for _, kind := range []string{"shaft", "tone"} {
		for _, ramp := range []float64{0, 10, 60, 600, 3600} {
			scenarios = append(scenarios, scenario{fmt.Sprintf("%s %s", kind, rampName(ramp)), kind, ramp, 1})
		}
	}
	scenarios = append(scenarios, scenario{"shaft step, no gravity", "shaft", 0, 0})

	// Control, added after the first look at the output (see E-010, run 1):
	// the same seeds without any fault. Every sample draws the same noise in
	// every scenario, so an onset that the control also has at the same
	// window is the noise, not the fault.
	nullOnsets := map[int64]map[int]bool{}
	fmt.Printf("\ncontrol: no fault, %.0f s\n", normalSec+3600+holdSec)
	for _, seed := range []int64{1, 2, 3} {
		gen := newVibration(seed, rate, "none", 3600, 1)
		tr, err := Run(gen, cfg)
		if err != nil {
			t.Fatal(err)
		}
		set := map[int]bool{}
		var at []string
		for _, o := range tr.Onsets {
			set[o.Window] = true
			at = append(at, fmt.Sprintf("%.1f s", float64(int64(o.Window+1)*int64(cfg.FFTWindow))/rate))
		}
		nullOnsets[seed] = set
		hours := float64(tr.Windows()-tr.Learning) * float64(cfg.FFTWindow) / rate / 3600
		fmt.Printf("  seed %d: %d onsets (%.1f per hour) at %v\n", seed, len(tr.Onsets), float64(len(tr.Onsets))/hours, at)
	}

	fmt.Printf("\nE-010: vibration profile at %d Hz, window %d, baseline %d windows, alpha %.2f\n",
		rate, cfg.FFTWindow, cfg.BaselineWindows, alphaOf(cfg))
	fmt.Printf("\n%-24s %4s %8s %9s %10s %-15s %6s %9s %10s %7s %8s %12s\n",
		"scenario", "seed", "detected", "latency", "ramp done", "driven by", "false", "abn in A", "RMS max z", "RMS in A", "not null", "first latency")
	for _, sc := range scenarios {
		for _, seed := range []int64{1, 2, 3} {
			gen := newVibration(seed, rate, sc.kind, sc.ramp, sc.gravity)
			probe := newRMSProbe(cfg, gen.faultStart)
			tr, err := Run(probe.tee(gen), cfg)
			if err != nil {
				t.Fatal(err)
			}
			m := Manifest{Stream: "model", Format: FormatJSONL, SampleRate: rate, Segments: []Segment{
				{Name: "normal", Label: LabelNormal, Start: 0, End: gen.faultStart},
				{Name: "fault", Label: LabelAbnormal, Start: gen.faultStart, End: gen.total},
			}}
			r, err := Score(m, tr)
			if err != nil {
				t.Fatal(err)
			}
			ab := r.Segments[1]
			detected, latency, done, driver := "no", "-", "-", "-"
			if ab.Onsets > 0 {
				detected = "yes"
				latency = fmt.Sprintf("%.1f s", ab.OnsetLatency)
				if sc.ramp > 0 {
					done = fmt.Sprintf("%.0f%%", 100*math.Min(1, ab.OnsetLatency/sc.ramp))
				}
				driver = firstDriver(tr, gen.faultStart)
			}
			// Onsets in the fault that the control does not have (within a window).
			genuine, first := 0, "-"
			for _, o := range tr.Onsets {
				end := int64(o.Window+1) * int64(cfg.FFTWindow)
				if end-1 < gen.faultStart {
					continue
				}
				n := nullOnsets[seed]
				if n[o.Window] || n[o.Window-1] || n[o.Window+1] {
					continue
				}
				if genuine == 0 {
					first = fmt.Sprintf("%.1f s", float64(end-gen.faultStart)/rate)
				}
				genuine++
			}
			fmt.Printf("%-24s %4d %8s %9s %10s %-15s %6d %8.0f%% %10.2f %7s %8d %12s\n",
				sc.name, seed, detected, latency, done, driver, r.Normal.Onsets,
				100*float64(ab.AnomalyWindows)/float64(max(ab.Windows, 1)), probe.maxZ, yesNo(probe.entered), genuine, first)
		}
	}
}

func rampName(s float64) string {
	switch {
	case s == 0:
		return "step"
	case s < 60:
		return fmt.Sprintf("ramp %.0f s", s)
	case s < 3600:
		return fmt.Sprintf("ramp %.0f min", s/60)
	}
	return fmt.Sprintf("ramp %.0f h", s/3600)
}

func alphaOf(c sensor.SensorConfig) float64 {
	if c.BaselineAlpha > 0 {
		return c.BaselineAlpha
	}
	return 0.1
}

// firstDriver names what drove the first onset at or after sample start.
func firstDriver(tr Trace, start int64) string {
	for _, o := range tr.Onsets {
		if int64(o.Window+1)*int64(tr.WindowSize)-1 >= start {
			if o.Band != "" {
				return o.Signal + "/" + o.Band
			}
			return o.Signal
		}
	}
	return "-"
}

// vibration models the Z axis of the reference sensor (ADXL345 at 1600 Hz):
// gravity, a 50 Hz shaft with two harmonics, white sensor noise, and the
// 3.9 mg quantisation step. Normal for 30 s, then the fault grows linearly
// over the ramp and holds for 60 s.
type vibration struct {
	rng                  *rand.Rand
	rate                 float64
	kind                 string
	ramp, gravity        float64
	n, faultStart, total int64
}

const (
	normalSec = 30.0
	holdSec   = 60.0
	lsb       = 0.0039 // g per step, ±2 g range
)

func newVibration(seed int64, rate int, kind string, ramp, gravity float64) *vibration {
	return &vibration{
		rng: rand.New(rand.NewSource(seed)), rate: float64(rate), kind: kind, ramp: ramp, gravity: gravity,
		faultStart: int64(normalSec * float64(rate)),
		total:      int64((normalSec + ramp + holdSec) * float64(rate)),
	}
}

func (v *vibration) Next() (sensor.Sample, error) {
	if v.n >= v.total {
		return sensor.Sample{}, io.EOF
	}
	t := float64(v.n) / v.rate
	p := 0.0 // progress of the fault, 0 to 1
	if t >= normalSec {
		p = 1
		if v.ramp > 0 {
			p = math.Min(1, (t-normalSec)/v.ramp)
		}
	}
	shaft := 1.0
	tone := 0.0
	switch v.kind {
	case "shaft":
		shaft = 1 + 2*p
	case "tone":
		tone = 0.02 * p
	}
	w := 2 * math.Pi * t
	x := v.gravity +
		shaft*(0.03*math.Sin(w*50)+0.010*math.Sin(w*100)+0.004*math.Sin(w*150)) +
		tone*math.Sin(w*230) +
		0.012*v.rng.NormFloat64()
	x = math.Round(x/lsb) * lsb
	v.n++
	return sensor.Sample{T: t, Value: x}, nil
}

// rmsProbe runs a second copy of the worker's RMS detector on the same
// windows (DC included, the same configuration) to see whether it, on its
// own, ever reacts to the fault: the combined state hides which detector did.
type rmsProbe struct {
	det        *anomaly.Detector
	buf        []float64
	n          int64
	faultStart int64
	maxZ       float64
	entered    bool
}

func newRMSProbe(cfg sensor.SensorConfig, faultStart int64) *rmsProbe {
	return &rmsProbe{
		det: anomaly.NewDetector(anomaly.Config{
			SampleRate: cfg.SampleRate, WindowSize: cfg.FFTWindow / 2, BaselineWindows: cfg.BaselineWindows,
			EnterThreshold: cfg.EnterThreshold, ExitThreshold: cfg.ExitThreshold,
			MinStdDev: cfg.MinStdDev, Alpha: cfg.BaselineAlpha,
		}),
		buf:        make([]float64, 0, cfg.FFTWindow),
		faultStart: faultStart,
		maxZ:       math.Inf(-1),
	}
}

type teeSource struct {
	src sensor.SampleSource
	p   *rmsProbe
}

func (p *rmsProbe) tee(src sensor.SampleSource) sensor.SampleSource { return teeSource{src, p} }

func (s teeSource) Next() (sensor.Sample, error) {
	smp, err := s.src.Next()
	if err != nil {
		return smp, err
	}
	p := s.p
	p.buf = append(p.buf, smp.Value)
	p.n++
	if len(p.buf) == cap(p.buf) {
		p.det.IngestWindow(p.buf, smp.T)
		if p.n-1 >= p.faultStart { // the window ends inside the fault
			p.maxZ = math.Max(p.maxZ, p.det.LastZScore())
			p.entered = p.entered || p.det.State()
		}
		p.buf = p.buf[:0]
	}
	return smp, nil
}
