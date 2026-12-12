package evaluate

import (
	"errors"
	"fmt"
	"io"

	"github.com/casablanque-code/smart-manufacturing/edge/internal/sensor"
)

// Onset is a change of the combined state into anomaly.
type Onset struct {
	Window int    // 0-based window index
	Signal string // what drove it: "rms", "band" or "drift"
	Band   string // the band, for a band onset
}

// Trace is what the engine said about a stream, window by window.
type Trace struct {
	SampleRate int
	WindowSize int   // samples per window
	Samples    int64 // samples read; a trailing partial window is not processed
	Learning   int   // windows at the start that the engine learns as normal
	InAnomaly  []bool
	Onsets     []Onset
}

// Windows is the number of complete windows processed.
func (t Trace) Windows() int { return len(t.InAnomaly) }

// Run feeds every sample of src through the engine's per-sensor pipeline,
// synchronously, and records the combined anomaly state of every window.
func Run(src sensor.SampleSource, cfg sensor.SensorConfig) (Trace, error) {
	w, err := sensor.NewOfflineWorker(cfg)
	if err != nil {
		return Trace{}, err
	}
	tr := Trace{SampleRate: cfg.SampleRate, WindowSize: cfg.FFTWindow, Learning: cfg.BaselineWindows}
	state := false
	for {
		s, err := src.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return tr, fmt.Errorf("sample %d: %w", tr.Samples, err)
		}
		ev := w.Ingest(s)
		tr.Samples++
		if tr.Samples%int64(cfg.FFTWindow) != 0 {
			if ev != nil {
				return tr, fmt.Errorf("evaluate: event in the middle of window %d", tr.Windows())
			}
			continue
		}
		k := tr.Windows()
		if ev != nil {
			if ev.Window != k+1 {
				return tr, fmt.Errorf("evaluate: event names window %d, expected %d", ev.Window, k+1)
			}
			if ev.Event != nil {
				if ev.Event.Anomaly == state {
					return tr, fmt.Errorf("evaluate: window %d reports a transition to the state it is already in", k)
				}
				if ev.Event.Anomaly {
					tr.Onsets = append(tr.Onsets, Onset{Window: k, Signal: ev.Event.Signal, Band: ev.Event.Band})
				}
			} else if ev.IsAnomaly != state {
				return tr, fmt.Errorf("evaluate: window %d changes state without an event", k)
			}
			state = ev.IsAnomaly
		}
		tr.InAnomaly = append(tr.InAnomaly, state)
	}

	// The worker counts its own windows; disagreeing with it would mean this
	// file misreads the engine, and then no number below can be trusted.
	st := w.Stats()
	in := 0
	for _, a := range tr.InAnomaly {
		if a {
			in++
		}
	}
	if st.Windows != tr.Windows() || st.InAnomaly != in {
		return tr, fmt.Errorf("evaluate: engine counted %d windows (%d in anomaly), the evaluator %d (%d)",
			st.Windows, st.InAnomaly, tr.Windows(), in)
	}
	return tr, nil
}
