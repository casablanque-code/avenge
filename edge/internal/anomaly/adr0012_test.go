package anomaly_test

import (
	"math/rand"
	"testing"

	"github.com/casablanque-code/smart-manufacturing/edge/internal/anomaly"
)

// Tests of the options of ADR-0012. The defaults are covered by the other
// tests in this package, which run with every option off.

// level returns a window whose RMS is exactly v (a constant signal).
func level(n int, v float64) []float64 {
	w := make([]float64, n)
	for i := range w {
		w[i] = v
	}
	return w
}

func quietDetector(t *testing.T, mod func(*anomaly.Config)) (*anomaly.Detector, anomaly.Config, *rand.Rand) {
	t.Helper()
	cfg := anomaly.DefaultConfig()
	cfg.MinStdDev = 1e-6
	mod(&cfg)
	d := anomaly.NewDetector(cfg)
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < cfg.BaselineWindows+40; i++ {
		d.IngestWindow(level(cfg.WindowSize, 1+0.01*rng.NormFloat64()), float64(i))
	}
	if d.State() {
		t.Fatal("in anomaly on a steady level")
	}
	return d, cfg, rng
}

func TestPersistNeedsConsecutiveWindows(t *testing.T) {
	for _, persist := range []int{0, 3} {
		d, cfg, _ := quietDetector(t, func(c *anomaly.Config) { c.Persist = persist })
		spike := level(cfg.WindowSize, 2)
		d.IngestWindow(spike, 100)
		d.IngestWindow(spike, 101)
		if got, want := d.State(), persist == 0; got != want {
			t.Errorf("Persist %d: after 2 windows above threshold, state %v, want %v", persist, got, want)
		}
		d.IngestWindow(spike, 102)
		if !d.State() {
			t.Errorf("Persist %d: not in anomaly after 3 windows above threshold", persist)
		}
	}
}

func TestPersistResetsOnAQuietWindow(t *testing.T) {
	d, cfg, _ := quietDetector(t, func(c *anomaly.Config) { c.Persist = 3 })
	spike, calm := level(cfg.WindowSize, 2), level(cfg.WindowSize, 1)
	for i, w := range [][]float64{spike, spike, calm, spike, spike} {
		d.IngestWindow(w, float64(100+i))
		if d.State() {
			t.Fatalf("in anomaly at window %d without 3 consecutive windows above threshold", i)
		}
	}
}

// A ramp lasting a few time constants: the deviation-based spread learns the
// lag of the mean and holds z near 1; the difference-based one does not
// (E-013, one-minute ramps).
func TestSpreadFromDiffsKeepsZUnderARamp(t *testing.T) {
	zAfterRamp := func(diffs bool) float64 {
		d, cfg, rng := quietDetector(t, func(c *anomaly.Config) {
			c.SpreadFromDiffs = diffs
			c.EnterThreshold, c.ExitThreshold = 1e9, 1e9 // never enter: watch z only
		})
		for i := 0; i < 50; i++ {
			d.IngestWindow(level(cfg.WindowSize, 1+0.01*float64(i)+0.01*rng.NormFloat64()), float64(100+i))
		}
		return d.LastZScore()
	}
	plain, diffs := zAfterRamp(false), zAfterRamp(true)
	if plain > 2 {
		t.Errorf("deviation-based spread: z %.2f after the ramp, expected it held below 2", plain)
	}
	if diffs < 4 {
		t.Errorf("difference-based spread: z %.2f after the ramp, want at least 4", diffs)
	}
}

func TestReferenceRaisesAndClearsDrift(t *testing.T) {
	ref := anomaly.ReferenceConfig{Windows: 20, Alpha: 0.2, EnterRatio: 1.5, ExitRatio: 1.25}
	d, cfg, rng := quietDetector(t, func(c *anomaly.Config) { c.Reference = ref })
	if d.Drift() || d.DriftRatio() < 0.9 || d.DriftRatio() > 1.1 {
		t.Fatalf("steady level: drift %v, ratio %.2f", d.Drift(), d.DriftRatio())
	}
	// Double the level over 2,000 windows: far too slow for the z-score.
	k := 0.0
	for i := 0; i < 2000; i++ {
		was := d.Drift()
		d.IngestWindow(level(cfg.WindowSize, 1+float64(i)/2000+0.01*rng.NormFloat64()), k)
		k++
		if !was && d.Drift() && d.DriftRatio() < 1.5 {
			t.Fatalf("entered drift at ratio %.2f, below the enter ratio", d.DriftRatio())
		}
	}
	if !d.Drift() {
		t.Fatalf("level doubled: no drift (ratio %.2f)", d.DriftRatio())
	}
	// Back down to 1.3 times: stays in drift (hysteresis), then to 1: clears.
	for i := 0; i < 50; i++ {
		d.IngestWindow(level(cfg.WindowSize, 1.3), k)
		k++
	}
	if !d.Drift() {
		t.Errorf("at 1.3 times the reference drift cleared; exit ratio is 1.25")
	}
	for i := 0; i < 50; i++ {
		d.IngestWindow(level(cfg.WindowSize, 1), k)
		k++
	}
	if d.Drift() {
		t.Errorf("back at the reference, still in drift (ratio %.2f)", d.DriftRatio())
	}
}

func TestReferenceOffByDefault(t *testing.T) {
	d, cfg, _ := quietDetector(t, func(*anomaly.Config) {})
	for i := 0; i < 100; i++ {
		d.IngestWindow(level(cfg.WindowSize, 5), float64(100+i))
	}
	if d.Drift() || d.DriftRatio() != 0 {
		t.Errorf("no reference configured: drift %v, ratio %.2f", d.Drift(), d.DriftRatio())
	}
}

func TestBandDriftNamesTheBand(t *testing.T) {
	const rate = 1000
	cfg := anomaly.DefaultBandConfig()
	cfg.Reference = anomaly.ReferenceConfig{Windows: 20, Alpha: 0.2, EnterRatio: 1.5, ExitRatio: 1.25}
	bd := anomaly.NewBandDetector(anomaly.DefaultBands(rate), cfg)
	freqs := []float64{20, 100, 300, 450}
	power := []float64{1, 1, 1, 1}
	var r anomaly.BandResult
	for i := 0; i < 40; i++ {
		r = bd.Update(freqs, power)
	}
	if r.AnyDrift {
		t.Fatal("steady spectrum in drift")
	}
	for i := 0; i < 2000; i++ {
		power[2] = 1 + 3*float64(i)/2000 // the fault band's energy x4, its RMS x2
		r = bd.Update(freqs, power)
	}
	if !r.AnyDrift || r.DriftBand != "fault" {
		t.Fatalf("fault band doubled: AnyDrift %v, DriftBand %q", r.AnyDrift, r.DriftBand)
	}
	for _, st := range bd.Bands() {
		if st.Band.Name != "fault" && st.Drift {
			t.Errorf("band %s in drift without a change", st.Band.Name)
		}
	}
}
