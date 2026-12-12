//go:build !race

package evaluate

import (
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/casablanque-code/smart-manufacturing/edge/internal/anomaly"
	"github.com/casablanque-code/smart-manufacturing/edge/internal/fft"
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

// TestExperimentFalseAlarms is the harness of experiment E-011
// (docs/experiments/E-011-false-alarms.md): ten seeds of one hour of a steady
// background, every onset a false alarm. It prints a table; it asserts
// nothing. Skipped unless asked for:
//
//	AVENGE_EXPERIMENT=false-alarms go test -count=1 -timeout 30m -run TestExperimentFalseAlarms -v ./internal/evaluate
func TestExperimentFalseAlarms(t *testing.T) {
	if os.Getenv("AVENGE_EXPERIMENT") != "false-alarms" {
		t.Skip("experiment harness; set AVENGE_EXPERIMENT=false-alarms to run")
	}
	const hour = 3600.0
	quiet := func(rng *rand.Rand, t float64) float64 {
		return 0.020*math.Sin(2*math.Pi*120*t) + rng.NormFloat64()*0.004
	}
	ambient := func(rng *rand.Rand, t float64) float64 {
		v := 0.030*math.Sin(2*math.Pi*120*t) + 0.010*math.Sin(2*math.Pi*360*t)
		return v + rng.NormFloat64()*0.010*(1+0.15*math.Sin(2*math.Pi*0.3*t))
	}
	backgrounds := []struct {
		id, profile string
		rate        int
		step        float64
		fn          func(*rand.Rand, float64) float64
	}{
		{"V1 vibration, 1 g", "vibration", 1600, lsb, referenceAxis(1)},
		{"V2 vibration, no gravity", "vibration", 1600, lsb, referenceAxis(0)},
		{"A1 quiet room", "audio", 16000, 1.0 / 32768, quiet},
		{"A2 steady ambient", "audio", 16000, 1.0 / 32768, ambient},
	}
	seeds := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	fmt.Printf("\nE-011: %d seeds of %.0f s per background\n", len(seeds), hour)
	for _, bg := range backgrounds {
		res, err := profile.Resolve(profile.Settings{Profile: bg.profile, SensorID: "e011", SampleRate: bg.rate})
		if err != nil {
			t.Fatal(err)
		}
		cfg := res.Sensor
		type out struct {
			onsets   []Onset
			episodes []int // windows per anomaly episode
			hours    float64
			err      error
		}
		outs := make([]out, len(seeds))
		var wg sync.WaitGroup
		for i, seed := range seeds {
			wg.Add(1)
			go func() {
				defer wg.Done()
				src := &modelSource{rng: rand.New(rand.NewSource(seed)), rate: float64(bg.rate),
					total: int64(hour * float64(bg.rate)), fn: bg.fn, step: bg.step}
				tr, err := Run(src, cfg)
				if err != nil {
					outs[i].err = err
					return
				}
				m := Manifest{Stream: "model", Format: FormatJSONL, SampleRate: bg.rate,
					Segments: []Segment{{Name: "steady", Label: LabelNormal, Start: 0, End: src.total}}}
				r, err := Score(m, tr)
				if err != nil {
					outs[i].err = err
					return
				}
				outs[i].onsets = tr.Onsets
				outs[i].hours = r.Normal.Seconds / 3600
				run := 0
				for k := tr.Learning; k < tr.Windows(); k++ {
					if tr.InAnomaly[k] {
						run++
						continue
					}
					if run > 0 {
						outs[i].episodes = append(outs[i].episodes, run)
					}
					run = 0
				}
				if run > 0 {
					outs[i].episodes = append(outs[i].episodes, run)
				}
			}()
		}
		wg.Wait()

		total, hours := 0, 0.0
		drivers := map[string]int{}
		var perSeed []int
		var episodes []int
		for _, o := range outs {
			if o.err != nil {
				t.Fatal(o.err)
			}
			total += len(o.onsets)
			hours += o.hours
			perSeed = append(perSeed, len(o.onsets))
			episodes = append(episodes, o.episodes...)
			for _, on := range o.onsets {
				d := on.Signal
				if on.Band != "" {
					d += "/" + on.Band
				}
				drivers[d]++
			}
		}
		sort.Ints(episodes)
		winSec := float64(cfg.FFTWindow) / float64(bg.rate)
		fmt.Printf("\n%s (profile %s, %d Hz, window %.0f ms)\n", bg.id, bg.profile, bg.rate, winSec*1000)
		fmt.Printf("  onsets per seed : %v\n", perSeed)
		fmt.Printf("  total           : %d in %.2f h scored = %.2f per hour (95%% upper bound %.2f per hour)\n",
			total, hours, float64(total)/hours, poissonUpper95(total)/hours)
		fmt.Printf("  driven by       : %s\n", sortedCounts(drivers))
		if len(episodes) > 0 {
			fmt.Printf("  episode length  : median %d windows (%.2f s), max %d windows (%.2f s)\n",
				episodes[len(episodes)/2], float64(episodes[len(episodes)/2])*winSec,
				episodes[len(episodes)-1], float64(episodes[len(episodes)-1])*winSec)
		}
	}
}

// referenceAxis is the steady Z axis of the reference sensor, the model of
// E-010's control and E-011's V1/V2 (before quantisation): gravity, a 50 Hz
// shaft with two harmonics, white sensor noise. It draws one normal number
// per sample, like vibration.Next, so the same seed gives the same noise.
func referenceAxis(gravity float64) func(*rand.Rand, float64) float64 {
	return func(rng *rand.Rand, t float64) float64 {
		w := 2 * math.Pi * t
		return gravity + 0.03*math.Sin(w*50) + 0.010*math.Sin(w*100) + 0.004*math.Sin(w*150) + 0.012*rng.NormFloat64()
	}
}

// modelSource yields fn(rng, t) at a fixed rate, quantised to step.
type modelSource struct {
	rng      *rand.Rand
	rate     float64
	n, total int64
	fn       func(*rand.Rand, float64) float64
	step     float64
}

func (s *modelSource) Next() (sensor.Sample, error) {
	if s.n >= s.total {
		return sensor.Sample{}, io.EOF
	}
	t := float64(s.n) / s.rate
	s.n++
	return sensor.Sample{T: t, Value: math.Round(s.fn(s.rng, t)/s.step) * s.step}, nil
}

// poissonUpper95 is the one-sided 95% upper bound on the mean of a Poisson
// count of k: the mean at which seeing k or fewer has probability 0.05.
func poissonUpper95(k int) float64 {
	cdf := func(lambda float64) float64 {
		term, sum := math.Exp(-lambda), 0.0
		for i := 0; i <= k; i++ {
			if i > 0 {
				term *= lambda / float64(i)
			}
			sum += term
		}
		return sum
	}
	lo, hi := 0.0, float64(k)+50
	for range 100 {
		mid := (lo + hi) / 2
		if cdf(mid) > 0.05 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return hi
}

func sortedCounts(m map[string]int) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return m[keys[i]] > m[keys[j]] || (m[keys[i]] == m[keys[j]] && keys[i] < keys[j]) })
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s %d", k, m[k])
	}
	if b.Len() == 0 {
		return "-"
	}
	return b.String()
}

func TestPoissonUpper95(t *testing.T) {
	// Textbook values: 2.996 for no event, 4.744 for one, 10.513 for five.
	for k, want := range map[int]float64{0: 2.996, 1: 4.744, 5: 10.513} {
		if got := poissonUpper95(k); math.Abs(got-want) > 0.002 {
			t.Errorf("k=%d: %.4f, want %.3f", k, got, want)
		}
	}
}

// TestExperimentFalseAlarmCauses is the harness of experiment E-012
// (docs/experiments/E-012-false-alarm-causes.md): variants of the vibration
// profile, each measured for false alarms (E-011's V1) and for detection
// (E-010's scenarios). It prints; it asserts nothing. Skipped unless asked:
//
//	AVENGE_EXPERIMENT=false-alarm-causes go test -count=1 -timeout 30m -run TestExperimentFalseAlarmCauses -v ./internal/evaluate
func TestExperimentFalseAlarmCauses(t *testing.T) {
	if os.Getenv("AVENGE_EXPERIMENT") != "false-alarm-causes" {
		t.Skip("experiment harness; set AVENGE_EXPERIMENT=false-alarm-causes to run")
	}
	const rate = 1600
	base, err := profile.Resolve(profile.Settings{Profile: "vibration", SensorID: "e012", SampleRate: rate})
	if err != nil {
		t.Fatal(err)
	}
	winSec := float64(base.Sensor.FFTWindow) / rate
	tau := func(sec float64) func(*sensor.SensorConfig) {
		return func(c *sensor.SensorConfig) { c.BaselineAlpha = winSec / sec }
	}
	thresholds := func(c *sensor.SensorConfig) { c.EnterThreshold, c.ExitThreshold = 5.0, 3.5 }
	variants := []struct {
		id, what string
		apply    func(*sensor.SensorConfig)
	}{
		{"F0", "as it is", func(*sensor.SensorConfig) {}},
		{"F1a", "time constant 10 s", tau(10)},
		{"F1b", "time constant 30 s", tau(30)},
		{"F2", "thresholds 5.0 / 5.5, clear 3.5", thresholds},
		{"F3a", "0-50 Hz band removed", func(c *sensor.SensorConfig) {
			c.Bands = []anomaly.FreqBand{{Name: "harmonic", LoHz: 50, HiHz: 150}, {Name: "fault", LoHz: 150, HiHz: 400}, {Name: "hf_noise", LoHz: 400, HiHz: 800}}
		}},
		{"F3b", "two bands 0-400, 400-800 Hz", func(c *sensor.SensorConfig) {
			c.Bands = []anomaly.FreqBand{{Name: "low", LoHz: 0, HiHz: 400}, {Name: "high", LoHz: 400, HiHz: 800}}
		}},
		{"F5", "audio-like: 30 s, 5.0 / 5.5, 10 s learned", func(c *sensor.SensorConfig) {
			tau(30)(c)
			thresholds(c)
			c.BaselineWindows = int(math.Round(10 / winSec))
		}},
	}
	type det struct {
		kind string
		ramp float64
	}
	dets := []det{{"shaft", 0}, {"tone", 0}, {"shaft", 10}, {"tone", 10}, {"shaft", 60}, {"tone", 60}, {"shaft", 600}, {"tone", 600}}
	seeds := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	detSeeds := []int64{1, 2, 3}

	fmt.Printf("\nE-012: vibration profile at %d Hz, window %.0f ms; false alarms on 10 x 1 h of E-011's V1, detection on E-010's scenarios (seeds 1-3)\n",
		rate, winSec*1000)
	for _, v := range variants {
		cfg := base.Sensor
		v.apply(&cfg)

		// False alarms, seeds in parallel.
		counts := make([]int, len(seeds))
		drv := make([]map[string]int, len(seeds))
		hours := make([]float64, len(seeds))
		errs := make([]error, len(seeds))
		var wg sync.WaitGroup
		for i, seed := range seeds {
			wg.Add(1)
			go func() {
				defer wg.Done()
				src := &modelSource{rng: rand.New(rand.NewSource(seed)), rate: rate, total: 3600 * rate, fn: referenceAxis(1), step: lsb}
				tr, err := Run(src, cfg)
				if err != nil {
					errs[i] = err
					return
				}
				counts[i] = len(tr.Onsets)
				hours[i] = float64(tr.Windows()-tr.Learning) * winSec / 3600
				drv[i] = map[string]int{}
				for _, o := range tr.Onsets {
					d := o.Signal
					if o.Band != "" {
						d += "/" + o.Band
					}
					drv[i][d]++
				}
			}()
		}
		wg.Wait()
		total, h := 0, 0.0
		drivers := map[string]int{}
		for i := range seeds {
			if errs[i] != nil {
				t.Fatal(errs[i])
			}
			total += counts[i]
			h += hours[i]
			for k, n := range drv[i] {
				drivers[k] += n
			}
		}
		perHour := float64(total) / h

		// Detection: genuine onsets against the variant's own no-fault control.
		null := map[int64]map[int]bool{}
		for _, seed := range detSeeds {
			tr, err := Run(newVibration(seed, rate, "none", 600, 1), cfg)
			if err != nil {
				t.Fatal(err)
			}
			null[seed] = map[int]bool{}
			for _, o := range tr.Onsets {
				null[seed][o.Window] = true
			}
		}
		var cells []string
		stepsOK, ramps10 := true, 0
		for _, d := range dets {
			found := 0
			var lats []float64
			for _, seed := range detSeeds {
				gen := newVibration(seed, rate, d.kind, d.ramp, 1)
				tr, err := Run(gen, cfg)
				if err != nil {
					t.Fatal(err)
				}
				if lat, ok := firstGenuine(tr, null[seed], gen.faultStart, rate); ok {
					found++
					lats = append(lats, lat)
					if d.ramp == 0 && lat > 2 {
						stepsOK = false
					}
				} else if d.ramp == 0 {
					stepsOK = false
				}
			}
			if d.ramp == 10 {
				ramps10 += found
			}
			cell := fmt.Sprintf("%s %s %d/3", d.kind, rampName(d.ramp), found)
			if len(lats) > 0 {
				sort.Float64s(lats)
				cell += fmt.Sprintf(" (%.1f s)", lats[len(lats)/2])
			}
			cells = append(cells, cell)
		}

		explains := v.id != "F0" && v.id != "F5" && perHour <= 1.75
		candidate := total <= 1 && stepsOK && ramps10 >= 5 // F0 detected 5 of 6 10 s ramps in E-010
		fmt.Printf("\n%s  %s\n", v.id, v.what)
		fmt.Printf("  false alarms : %d in %.2f h = %.2f per hour (95%% upper %.2f); per seed %v\n", total, h, perHour, poissonUpper95(total)/h, counts)
		fmt.Printf("  driven by    : %s\n", sortedCounts(drivers))
		fmt.Printf("  detection    : %s\n", strings.Join(cells, " | "))
		fmt.Printf("  steps ok %s, 10 s ramps %d/6, explains %s, candidate %s\n", yesNo(stepsOK), ramps10, yesNo(explains), yesNo(candidate))
	}
}

// firstGenuine returns the latency (seconds from start) of the first onset at
// or after start that the control does not have within one window.
func firstGenuine(tr Trace, null map[int]bool, start int64, rate int) (float64, bool) {
	for _, o := range tr.Onsets {
		end := int64(o.Window+1) * int64(tr.WindowSize)
		if end-1 < start || null[o.Window] || null[o.Window-1] || null[o.Window+1] {
			continue
		}
		return float64(end-start) / float64(rate), true
	}
	return 0, false
}

// TestExperimentSpreadLearnsDrift is the harness of experiment E-013
// (docs/experiments/E-013-spread-learns-drift.md). It drives the engine's
// band detector directly, configured as the worker configures it for the
// vibration profile, and compares its z-score in the last tenth of a ramp
// with the same deviation over the pre-fault spread and over a spread from
// window-to-window differences. It prints; it asserts nothing.
//
//	AVENGE_EXPERIMENT=spread-drift go test -count=1 -run TestExperimentSpreadLearnsDrift -v ./internal/evaluate
func TestExperimentSpreadLearnsDrift(t *testing.T) {
	if os.Getenv("AVENGE_EXPERIMENT") != "spread-drift" {
		t.Skip("experiment harness; set AVENGE_EXPERIMENT=spread-drift to run")
	}
	const rate = 1600
	res, err := profile.Resolve(profile.Settings{Profile: "vibration", SensorID: "e013", SampleRate: rate})
	if err != nil {
		t.Fatal(err)
	}
	cfg := res.Sensor
	// The worker's band configuration (sensor.newSensorWorker).
	bandCfg := anomaly.DefaultBandConfig()
	bandCfg.WarmupWindows = cfg.BaselineWindows
	bandCfg.EnterThreshold = cfg.EnterThreshold + 0.5
	bandCfg.ExitThreshold = cfg.ExitThreshold
	alpha := alphaOf(cfg)
	bandCfg.Alpha = alpha
	W := cfg.FFTWindow
	winSec := float64(W) / rate

	fmt.Printf("\nE-013: band detector of the vibration profile at %d Hz (window %d, alpha %.2f, enter %.1f); last 10%% of each ramp, medians\n",
		rate, W, alpha, bandCfg.EnterThreshold)
	fmt.Printf("%-6s %-7s %4s %8s %9s %8s %8s %11s\n", "fault", "ramp", "seed", "z", "z frozen", "spread x", "z diff", "verdict")
	for _, kind := range []string{"tone", "shaft"} {
		watch := map[string]string{"tone": "fault", "shaft": "harmonic"}[kind]
		for _, ramp := range []float64{60, 600, 3600} {
			for _, seed := range []int64{1, 2, 3} {
				gen := newVibration(seed, rate, kind, ramp, 1)
				bd := anomaly.NewBandDetector(anomaly.DefaultBands(rate), bandCfg)
				proc := fft.NewProcessor(W, rate)
				buf := make([]float64, W)
				idx := -1
				var prevMean, prevStd, s0, vd, prevX float64
				haveX := false
				var zs, zf, ratio, zd []float64
				for k := 0; ; k++ {
					full := true
					for i := 0; i < W; i++ {
						smp, err := gen.Next()
						if err != nil {
							full = false
							break
						}
						buf[i] = smp.Value
					}
					if !full {
						break
					}
					mean := 0.0
					for _, x := range buf {
						mean += x
					}
					mean /= float64(W)
					for i := range buf {
						buf[i] -= mean
					}
					freqs, power := proc.PowerSpectrum(buf)
					bd.Update(freqs, power)
					st := bd.Bands()
					if idx < 0 {
						for i, b := range st {
							if b.Band.Name == watch {
								idx = i
							}
						}
					}
					b := st[idx]
					x := b.BandRMS
					if haveX {
						d := x - prevX
						if vd == 0 {
							vd = d * d / 2
						} else {
							vd = (1-alpha)*vd + alpha*d*d/2
						}
					}
					endSec := float64(k+1) * winSec
					if endSec <= normalSec {
						s0 = b.StdDev // the spread just before the fault
					}
					from, to := normalSec+0.9*ramp, normalSec+ramp
					if k >= cfg.BaselineWindows+1 && endSec > from && endSec <= to {
						dev := x - prevMean
						zs = append(zs, b.ZScore)
						zf = append(zf, dev/s0)
						ratio = append(ratio, prevStd/s0)
						zd = append(zd, dev/math.Sqrt(vd))
					}
					prevMean, prevStd, prevX, haveX = b.Mean, b.StdDev, x, true
				}
				mz, mf, mr, md := median(zs), median(zf), median(ratio), median(zd)
				verdict := "neither"
				switch {
				case mz < 1.5 && mf > 4 && mr > 2:
					verdict = "confirmed"
				case mf < 4 || mz > 1.5:
					verdict = "refuted"
				}
				fmt.Printf("%-6s %-7s %4d %8.2f %9.2f %8.2f %8.2f %11s\n", kind, rampName(ramp)[5:], seed, mz, mf, mr, md, verdict)
			}
		}
	}
}

func median(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

// e014Candidate applies candidate K0..K5 of ADR-0012 to a resolved profile
// configuration. Time constants are converted to per-window factors with the
// profile's window length. K1..K4 are cumulative; K5 (run 2) is A without
// the difference-based spread, plus B and C.
func e014Candidate(id string, c *sensor.SensorConfig) {
	winSec := float64(c.FFTWindow) / float64(c.SampleRate)
	n := 0
	fmt.Sscanf(id, "K%d", &n)
	if n == 5 {
		c.BaselineAlpha = winSec / 30
		c.Persist = 3
		c.Reference = anomaly.ReferenceConfig{
			Windows: int(math.Round(20 / winSec)), Alpha: winSec / 30,
			EnterRatio: 1.5, ExitRatio: 1.25,
		}
		return
	}
	if n >= 1 { // A
		c.BaselineAlpha = winSec / 30
		c.SpreadFromDiffs = true
	}
	if n >= 2 { // B
		c.Persist = 3
	}
	if n >= 3 { // C
		c.Reference = anomaly.ReferenceConfig{
			Windows: int(math.Round(20 / winSec)), Alpha: winSec / 30,
			EnterRatio: 1.5, ExitRatio: 1.25,
		}
	}
	if n >= 4 { // D
		c.RMSWithoutDC = true
	}
}

// TestExperimentDetectorCandidates is the harness of experiment E-014
// (docs/experiments/E-014-detector-candidates.md): the candidates of
// ADR-0012 against E-011's false alarms, E-010's detection and the audio
// profile. It prints the rule's verdict per candidate; it asserts nothing.
//
//	AVENGE_EXPERIMENT=detector-candidates go test -count=1 -timeout 60m -run TestExperimentDetectorCandidates -v ./internal/evaluate
func TestExperimentDetectorCandidates(t *testing.T) {
	if os.Getenv("AVENGE_EXPERIMENT") != "detector-candidates" {
		t.Skip("experiment harness; set AVENGE_EXPERIMENT=detector-candidates to run")
	}
	resolve := func(prof string, rate int) sensor.SensorConfig {
		res, err := profile.Resolve(profile.Settings{Profile: prof, SensorID: "e014", SampleRate: rate})
		if err != nil {
			t.Fatal(err)
		}
		return res.Sensor
	}
	quiet := func(rng *rand.Rand, t float64) float64 {
		return 0.020*math.Sin(2*math.Pi*120*t) + rng.NormFloat64()*0.004
	}
	ambient := func(rng *rand.Rand, t float64) float64 {
		v := 0.030*math.Sin(2*math.Pi*120*t) + 0.010*math.Sin(2*math.Pi*360*t)
		return v + rng.NormFloat64()*0.010*(1+0.15*math.Sin(2*math.Pi*0.3*t))
	}
	// falseAlarms runs ten seeds of one hour and returns onsets, hours scored
	// and the drivers.
	falseAlarms := func(cfg sensor.SensorConfig, rate int, step float64, fn func(*rand.Rand, float64) float64) (int, float64, map[string]int) {
		seeds := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		counts := make([]int, len(seeds))
		hours := make([]float64, len(seeds))
		drv := make([]map[string]int, len(seeds))
		errs := make([]error, len(seeds))
		winSec := float64(cfg.FFTWindow) / float64(rate)
		var wg sync.WaitGroup
		for i, seed := range seeds {
			wg.Add(1)
			go func() {
				defer wg.Done()
				src := &modelSource{rng: rand.New(rand.NewSource(seed)), rate: float64(rate), total: 3600 * int64(rate), fn: fn, step: step}
				tr, err := Run(src, cfg)
				if err != nil {
					errs[i] = err
					return
				}
				counts[i] = len(tr.Onsets)
				hours[i] = float64(tr.Windows()-tr.Learning) * winSec / 3600
				drv[i] = map[string]int{}
				for _, o := range tr.Onsets {
					d := o.Signal
					if o.Band != "" {
						d += "/" + o.Band
					}
					drv[i][d]++
				}
			}()
		}
		wg.Wait()
		total, h, drivers := 0, 0.0, map[string]int{}
		for i := range seeds {
			if errs[i] != nil {
				t.Fatal(errs[i])
			}
			total += counts[i]
			h += hours[i]
			for k, n := range drv[i] {
				drivers[k] += n
			}
		}
		return total, h, drivers
	}

	const vibRate = 1600
	type scen struct {
		kind string
		ramp float64
	}
	scens := []scen{{"shaft", 0}, {"tone", 0}, {"shaft", 10}, {"tone", 10}, {"shaft", 60}, {"tone", 60},
		{"shaft", 600}, {"tone", 600}, {"shaft", 3600}, {"tone", 3600}}
	detSeeds := []int64{1, 2, 3}

	fmt.Printf("\nE-014: candidates of ADR-0012; vibration at %d Hz with gravity, audio at 16000 Hz\n", vibRate)
	ids := []string{"K0", "K1", "K2", "K3", "K4"}
	if s := os.Getenv("AVENGE_CANDIDATES"); s != "" {
		ids = strings.Split(s, ",") // run 2: AVENGE_CANDIDATES=K0,K5
	}
	for _, id := range ids {
		vib := resolve("vibration", vibRate)
		e014Candidate(id, &vib)
		aud := resolve("audio", 16000)
		e014Candidate(id, &aud)

		fa, faH, faDrv := falseAlarms(vib, vibRate, lsb, referenceAxis(1))
		a1, a1H, _ := falseAlarms(aud, 16000, 1.0/32768, quiet)
		a2, a2H, _ := falseAlarms(aud, 16000, 1.0/32768, ambient)

		// Detection against the candidate's own no-fault control of the same
		// length, in parallel over scenarios and seeds.
		type cell struct {
			found   int
			lats    []float64
			early   int // onsets after learning and before the fault (first 30 s)
			stepsOK bool
			inTime  bool
		}
		cells := make([]cell, len(scens))
		var wg sync.WaitGroup
		var mu sync.Mutex
		var firstErr error
		for si, sc := range scens {
			for _, seed := range detSeeds {
				wg.Add(1)
				go func() {
					defer wg.Done()
					ctl, err := Run(newVibration(seed, vibRate, "none", sc.ramp, 1), vib)
					if err == nil {
						gen := newVibration(seed, vibRate, sc.kind, sc.ramp, 1)
						var tr Trace
						tr, err = Run(gen, vib)
						if err == nil {
							null := map[int]bool{}
							for _, o := range ctl.Onsets {
								null[o.Window] = true
							}
							early := 0
							for _, o := range tr.Onsets {
								if int64(o.Window+1)*int64(tr.WindowSize) <= gen.faultStart {
									early++
								}
							}
							lat, ok := firstGenuine(tr, null, gen.faultStart, vibRate)
							mu.Lock()
							c := &cells[si]
							c.early += early
							limit := sc.ramp
							if sc.ramp == 0 {
								limit = 2
							}
							if ok && lat <= limit {
								c.found++
								c.lats = append(c.lats, lat)
							}
							mu.Unlock()
						}
					}
					if err != nil {
						mu.Lock()
						firstErr = err
						mu.Unlock()
					}
				}()
			}
		}
		wg.Wait()
		if firstErr != nil {
			t.Fatal(firstErr)
		}

		// Audio: a 3 kHz tone of 0.004 over the quiet room from 45 s.
		toneOK := 0
		var toneLats []float64
		for seed := int64(1); seed <= 5; seed++ {
			fn := func(rng *rand.Rand, ts float64) float64 {
				v := quiet(rng, ts)
				if ts >= 45 {
					v += 0.004 * math.Sin(2*math.Pi*3000*ts)
				}
				return v
			}
			src := &modelSource{rng: rand.New(rand.NewSource(seed)), rate: 16000, total: 60 * 16000, fn: fn, step: 1.0 / 32768}
			tr, err := Run(src, aud)
			if err != nil {
				t.Fatal(err)
			}
			for _, o := range tr.Onsets {
				end := float64(int64(o.Window+1)*int64(tr.WindowSize)) / 16000
				if end >= 45 {
					if end-45 <= 1 {
						toneOK++
						toneLats = append(toneLats, end-45)
					}
					break
				}
			}
		}

		// The rule of ADR-0012.
		pass := map[string]bool{
			"V1 at most 1 in 10 h":         fa <= 1,
			"steps within 2 s":             true,
			"10 s to 10 min ramps in time": true,
			"nothing in the first 30 s":    true,
			"A1, A2 at most 1 in 10 h":     a1 <= 1 && a2 <= 1,
			"audio tone within 1 s, 5/5":   toneOK == 5,
		}
		var parts []string
		for si, sc := range scens {
			c := cells[si]
			if c.early > 0 {
				pass["nothing in the first 30 s"] = false
			}
			switch {
			case sc.ramp == 0 && c.found < 3:
				pass["steps within 2 s"] = false
			case sc.ramp > 0 && sc.ramp <= 600 && c.found < 3:
				pass["10 s to 10 min ramps in time"] = false
			}
			p := fmt.Sprintf("%s %s %d/3", sc.kind, rampName(sc.ramp), c.found)
			if len(c.lats) > 0 {
				sort.Float64s(c.lats)
				p += fmt.Sprintf(" (%.1f s)", c.lats[len(c.lats)/2])
			}
			if c.early > 0 {
				p += fmt.Sprintf(" [%d early]", c.early)
			}
			parts = append(parts, p)
		}
		var failed []string
		for _, k := range []string{"V1 at most 1 in 10 h", "steps within 2 s", "10 s to 10 min ramps in time",
			"nothing in the first 30 s", "A1, A2 at most 1 in 10 h", "audio tone within 1 s, 5/5"} {
			if !pass[k] {
				failed = append(failed, k)
			}
		}
		verdict := "QUALIFIES"
		if len(failed) > 0 {
			verdict = "fails: " + strings.Join(failed, "; ")
		}
		sort.Float64s(toneLats)
		toneMed := math.NaN()
		if len(toneLats) > 0 {
			toneMed = toneLats[len(toneLats)/2]
		}
		fmt.Printf("\n%s\n", id)
		fmt.Printf("  V1 false alarms : %d in %.2f h = %.2f per hour (95%% upper %.2f); %s\n", fa, faH, float64(fa)/faH, poissonUpper95(fa)/faH, sortedCounts(faDrv))
		fmt.Printf("  detection       : %s\n", strings.Join(parts, " | "))
		fmt.Printf("  audio           : A1 %d in %.2f h, A2 %d in %.2f h; tone %d/5 within 1 s (median %.2f s)\n", a1, a1H, a2, a2H, toneOK, toneMed)
		fmt.Printf("  verdict         : %s\n", verdict)
	}
}
