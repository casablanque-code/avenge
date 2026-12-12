package evaluate

import (
	"fmt"
	"sort"
)

// Rules of attribution (they decide every number, so they are written here
// and in docs/experiments/README.md, not only in the code):
//
//   - Window k covers samples [k*W, (k+1)*W). The engine decides when the
//     last sample of a window arrives, so a window belongs to the segment
//     that holds its last sample.
//   - A window that starts in another segment (or in a gap) straddles a
//     join. Onsets on such windows are counted separately: the joins of a
//     constructed stream are discontinuities a real machine does not have.
//   - The first Learning windows are what the engine learns as normal. They
//     are not scored, and every one of their samples must lie in a normal
//     segment; otherwise the run is refused, because a baseline learned on
//     abnormal data would make every later number meaningless.
//   - An onset is a window in anomaly whose previous window was not.
//   - Latency is from the start of a segment to the end of the first window
//     of that segment that reports the event: the moment the engine knew.

// SegmentResult is the outcome for one segment.
type SegmentResult struct {
	Segment
	Windows          int     `json:"windows"`            // scored windows
	AnomalyWindows   int     `json:"anomaly_windows"`    // scored windows in anomaly
	Onsets           int     `json:"onsets"`             // onsets on scored windows
	OnsetsAtJoin     int     `json:"onsets_at_join"`     // of which on a window straddling a join
	EnteredInAnomaly bool    `json:"entered_in_anomaly"` // the window before its first scored one was in anomaly
	OnsetLatency     float64 `json:"onset_latency_s"`    // to the first onset, seconds; -1 without one
	AnomalyLatency   float64 `json:"anomaly_latency_s"`  // to the first window in anomaly, seconds; -1 without one
	Learning         bool    `json:"learning"`           // not scored: covered by the learning period
}

// ClassResult summarises the segments of one label.
type ClassResult struct {
	Segments         int     `json:"segments"`           // scored segments
	Seconds          float64 `json:"seconds"`            // scored duration
	Windows          int     `json:"windows"`            // scored windows
	AnomalyWindows   int     `json:"anomaly_windows"`    // of which in anomaly
	Onsets           int     `json:"onsets"`             // onsets
	OnsetsAtJoin     int     `json:"onsets_at_join"`     // of which on a join
	WithOnset        int     `json:"with_onset"`         // segments with at least one onset
	WithAnomaly      int     `json:"with_anomaly"`       // segments with at least one window in anomaly
	EnteredInAnomaly int     `json:"entered_in_anomaly"` // segments entered while already in anomaly
	OnsetsPerHour    float64 `json:"onsets_per_hour"`
	MedianLatency    float64 `json:"median_onset_latency_s"` // over segments with an onset; -1 if none
	MaxLatency       float64 `json:"max_onset_latency_s"`    // -1 if none
}

// Result is the full score of one run.
type Result struct {
	SampleRate       int             `json:"sample_rate"`
	WindowSize       int             `json:"window_size"`
	Samples          int64           `json:"samples"`
	Windows          int             `json:"windows"`
	LearningWindows  int             `json:"learning_windows"`
	UnlabelledWindow int             `json:"unlabelled_windows"` // scored windows in no segment
	Onsets           int             `json:"onsets"`             // all onsets after learning
	Normal           ClassResult     `json:"normal"`
	Abnormal         ClassResult     `json:"abnormal"`
	Segments         []SegmentResult `json:"segments"`
	Warnings         []string        `json:"warnings,omitempty"`
}

// Score compares a trace with the manifest's truth.
func Score(m Manifest, tr Trace) (Result, error) {
	W := int64(tr.WindowSize)
	if W <= 0 || tr.SampleRate <= 0 {
		return Result{}, fmt.Errorf("evaluate: trace has no window size or sample rate")
	}
	if tr.SampleRate != m.SampleRate {
		return Result{}, fmt.Errorf("evaluate: engine ran at %d Hz, the manifest says %d Hz", tr.SampleRate, m.SampleRate)
	}
	res := Result{
		SampleRate:      tr.SampleRate,
		WindowSize:      tr.WindowSize,
		Samples:         tr.Samples,
		Windows:         tr.Windows(),
		LearningWindows: tr.Learning,
	}
	learnEnd := int64(tr.Learning) * W
	if tr.Windows() < tr.Learning {
		return Result{}, fmt.Errorf("evaluate: the stream has %d complete windows, fewer than the %d the engine learns from; nothing can be scored",
			tr.Windows(), tr.Learning)
	}
	if err := checkLearning(m.Segments, learnEnd); err != nil {
		return Result{}, err
	}

	last := m.Segments[len(m.Segments)-1].End
	switch {
	case tr.Samples < last:
		res.Warnings = append(res.Warnings, fmt.Sprintf(
			"the stream has %d samples but the manifest labels up to %d; the missing part is not scored", tr.Samples, last))
	case tr.Samples > last:
		res.Warnings = append(res.Warnings, fmt.Sprintf(
			"the stream has %d samples after the last segment; they are not scored", tr.Samples-last))
	}
	if rest := tr.Samples % W; rest != 0 {
		res.Warnings = append(res.Warnings, fmt.Sprintf(
			"the last %d samples do not fill a window and are not processed", rest))
	}

	onsetAt := make(map[int]bool, len(tr.Onsets))
	for _, o := range tr.Onsets {
		onsetAt[o.Window] = true
	}

	segs := make([]SegmentResult, len(m.Segments))
	for i, s := range m.Segments {
		segs[i] = SegmentResult{Segment: s, OnsetLatency: -1, AnomalyLatency: -1}
	}
	seen := make([]bool, len(segs))
	si := 0
	for k := tr.Learning; k < tr.Windows(); k++ {
		first, lastSample := int64(k)*W, int64(k+1)*W-1
		for si < len(segs) && segs[si].End <= lastSample {
			si++
		}
		onset := onsetAt[k]
		if onset {
			res.Onsets++
		}
		if si == len(segs) || segs[si].Start > lastSample {
			res.UnlabelledWindow++
			continue
		}
		sr := &segs[si]
		if !seen[si] {
			seen[si] = true
			sr.EnteredInAnomaly = k > 0 && tr.InAnomaly[k-1]
		}
		sr.Windows++
		secs := float64(lastSample+1-sr.Start) / float64(tr.SampleRate)
		if tr.InAnomaly[k] {
			sr.AnomalyWindows++
			if sr.AnomalyLatency < 0 {
				sr.AnomalyLatency = secs
			}
		}
		if onset {
			sr.Onsets++
			if first < sr.Start {
				sr.OnsetsAtJoin++
			}
			if sr.OnsetLatency < 0 {
				sr.OnsetLatency = secs
			}
		}
	}
	for i := range segs {
		// Nothing of it was scored because the engine was still learning
		// (the rest of it may sit in a window that straddles the next join).
		segs[i].Learning = segs[i].Windows == 0 && segs[i].Start < learnEnd
	}
	res.Segments = segs
	res.Normal = summarise(segs, LabelNormal, W, tr.SampleRate)
	res.Abnormal = summarise(segs, LabelAbnormal, W, tr.SampleRate)
	return res, nil
}

// checkLearning refuses a run whose learning period is not wholly covered by
// normal segments.
func checkLearning(segs []Segment, learnEnd int64) error {
	covered := int64(0)
	for _, s := range segs {
		if covered >= learnEnd {
			return nil
		}
		if s.Start > covered {
			return fmt.Errorf("evaluate: the engine learns samples 0 to %d as normal, but samples %d to %d are not labelled",
				learnEnd, covered, s.Start)
		}
		if s.Label != LabelNormal {
			return fmt.Errorf("evaluate: the engine learns samples 0 to %d as normal, but segment %q (from %d) is %s; put normal segments first",
				learnEnd, s.Name, s.Start, s.Label)
		}
		covered = s.End
	}
	if covered < learnEnd {
		return fmt.Errorf("evaluate: the engine learns samples 0 to %d as normal, but the segments end at %d", learnEnd, covered)
	}
	return nil
}

func summarise(segs []SegmentResult, label string, W int64, rate int) ClassResult {
	c := ClassResult{MedianLatency: -1, MaxLatency: -1}
	var lat []float64
	for _, s := range segs {
		if s.Label != label || s.Windows == 0 {
			continue
		}
		c.Segments++
		c.Windows += s.Windows
		c.AnomalyWindows += s.AnomalyWindows
		c.Onsets += s.Onsets
		c.OnsetsAtJoin += s.OnsetsAtJoin
		if s.Onsets > 0 {
			c.WithOnset++
			lat = append(lat, s.OnsetLatency)
		}
		if s.AnomalyWindows > 0 {
			c.WithAnomaly++
		}
		if s.EnteredInAnomaly {
			c.EnteredInAnomaly++
		}
	}
	c.Seconds = float64(int64(c.Windows)*W) / float64(rate)
	if c.Seconds > 0 {
		c.OnsetsPerHour = float64(c.Onsets) * 3600 / c.Seconds
	}
	if len(lat) > 0 {
		sort.Float64s(lat)
		c.MaxLatency = lat[len(lat)-1]
		c.MedianLatency = lat[len(lat)/2]
		if len(lat)%2 == 0 {
			c.MedianLatency = (lat[len(lat)/2-1] + lat[len(lat)/2]) / 2
		}
	}
	return c
}
