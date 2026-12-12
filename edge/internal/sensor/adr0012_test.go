package sensor_test

import (
	"math"
	"math/rand"
	"testing"

	"github.com/casablanque-code/smart-manufacturing/edge/internal/anomaly"
	"github.com/casablanque-code/smart-manufacturing/edge/internal/sensor"
)

// A tone that grows over two minutes: with a kept reference (ADR-0012) the
// worker goes into anomaly with signal "drift", naming the band. The
// z-score detectors are switched off (thresholds out of reach), so that
// only the reference can raise an onset; without it the worker stays quiet.
func TestWorkerReportsDriftAgainstKeptReference(t *testing.T) {
	run := func(withRef bool) []*anomaly.Event {
		cfg := sensor.DefaultSensorConfig("drift")
		winSec := float64(cfg.FFTWindow) / float64(cfg.SampleRate)
		cfg.EnterThreshold, cfg.ExitThreshold = 1e6, 1e6-1
		if withRef {
			cfg.Reference = anomaly.ReferenceConfig{
				Windows: int(math.Round(20 / winSec)), Alpha: winSec / 30,
				EnterRatio: 1.5, ExitRatio: 1.25,
			}
		}
		w, err := sensor.NewOfflineWorker(cfg)
		if err != nil {
			t.Fatal(err)
		}
		rng := rand.New(rand.NewSource(1))
		rate := float64(cfg.SampleRate)
		var events []*anomaly.Event
		for i := 0; i < int(300*rate); i++ {
			ts := float64(i) / rate
			amp := 0.01 // the tone, grown 1x to 4x between 60 s and 180 s
			if ts > 60 {
				amp *= 1 + 3*math.Min((ts-60)/120, 1)
			}
			v := 0.05*math.Sin(2*math.Pi*20*ts) + amp*math.Sin(2*math.Pi*230*ts) + 0.01*rng.NormFloat64()
			if ev := w.Ingest(sensor.Sample{T: ts, Value: v}); ev != nil && ev.Event != nil {
				events = append(events, ev.Event)
			}
		}
		return events
	}
	var drift *anomaly.Event
	for _, ev := range run(true) {
		if ev.Anomaly && ev.Signal == "drift" && ev.T > 60 {
			drift = ev
			break
		}
	}
	if drift == nil {
		t.Fatal("with a kept reference: no drift onset after the tone grew")
	}
	if drift.Band != "fault" {
		t.Errorf("drift onset names band %q, want fault", drift.Band)
	}
	if evs := run(false); len(evs) != 0 {
		t.Fatalf("without a reference: %d events, first at %.1f s", len(evs), evs[0].T)
	}
}
