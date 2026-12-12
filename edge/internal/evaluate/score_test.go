package evaluate

import (
	"strings"
	"testing"
)

// trace builds a trace of windows of 10 samples at 10 Hz (one window per
// second) from a string: '.' normal, 'A' in anomaly.
func trace(states string, learning int) Trace {
	tr := Trace{SampleRate: 10, WindowSize: 10, Learning: learning, Samples: int64(len(states)) * 10}
	for k, c := range states {
		in := c == 'A'
		tr.InAnomaly = append(tr.InAnomaly, in)
		if in && (k == 0 || states[k-1] != 'A') {
			tr.Onsets = append(tr.Onsets, Onset{Window: k, Signal: "band", Band: "high"})
		}
	}
	return tr
}

func seg(name, label string, fromSec, toSec int64) Segment {
	return Segment{Name: name, Label: label, Start: fromSec * 10, End: toSec * 10}
}

func manifest(segs ...Segment) Manifest {
	return Manifest{Stream: "x", Format: FormatPCMS16LE, SampleRate: 10, Segments: segs}
}

func TestScoreCountsFalseAlarmsAndDetections(t *testing.T) {
	//            0123456789012345678901234567890
	tr := trace("..........A.........AAA..AA....", 5)
	m := manifest(
		seg("n0", LabelNormal, 0, 10),
		seg("n1", LabelNormal, 10, 20),   // false onset at 10 s, on the first window
		seg("a0", LabelAbnormal, 20, 25), // onset at 20 s
		seg("a1", LabelAbnormal, 25, 31), // onset at 25 s
	)
	r, err := Score(m, tr)
	if err != nil {
		t.Fatal(err)
	}
	if r.Normal.Onsets != 1 || r.Normal.WithOnset != 1 || r.Normal.Segments != 2 {
		t.Fatalf("normal: %+v", r.Normal)
	}
	// n0 is scored from 5 s (after learning): 5 + 10 = 15 s of normal.
	if r.Normal.Seconds != 15 || r.Normal.OnsetsPerHour != 240 {
		t.Fatalf("normal duration %.1f s, %.1f per hour", r.Normal.Seconds, r.Normal.OnsetsPerHour)
	}
	if r.Abnormal.WithOnset != 2 || r.Abnormal.Segments != 2 || r.Abnormal.AnomalyWindows != 5 {
		t.Fatalf("abnormal: %+v", r.Abnormal)
	}
	// The decision comes at the end of the window: one second after the start.
	if r.Abnormal.MedianLatency != 1 || r.Abnormal.MaxLatency != 1 {
		t.Fatalf("latency %v / %v", r.Abnormal.MedianLatency, r.Abnormal.MaxLatency)
	}
	if r.Onsets != 3 {
		t.Fatalf("onsets %d", r.Onsets)
	}
}

func TestScoreCarriedOverAnomalyIsNotAnOnset(t *testing.T) {
	tr := trace(".....AAAAAAAAAA.....", 5)
	m := manifest(
		seg("n0", LabelNormal, 0, 5),
		seg("a0", LabelAbnormal, 5, 10),
		seg("a1", LabelAbnormal, 10, 15), // still in anomaly from a0: no onset of its own
		seg("n1", LabelNormal, 15, 20),
	)
	r, err := Score(m, tr)
	if err != nil {
		t.Fatal(err)
	}
	a1 := r.Segments[2]
	if a1.Onsets != 0 || !a1.EnteredInAnomaly || a1.AnomalyWindows != 5 || a1.AnomalyLatency != 1 {
		t.Fatalf("a1: %+v", a1)
	}
	if r.Abnormal.WithOnset != 1 || r.Abnormal.WithAnomaly != 2 || r.Abnormal.EnteredInAnomaly != 1 {
		t.Fatalf("abnormal: %+v", r.Abnormal)
	}
	if r.Segments[0].Windows != 0 || !r.Segments[0].Learning || r.Normal.Segments != 1 {
		t.Fatalf("the learning segment was scored: %+v", r.Segments[0])
	}
	md := Markdown(Meta{Config: "box\n"}, r, false)
	if !strings.Contains(md, "| a1 | abnormal |") || strings.Contains(md, "| a0 |") {
		t.Fatalf("report lists the wrong segments:\n%s", md)
	}
}

func TestScoreOnsetOnAJoin(t *testing.T) {
	// Windows of 10 samples; the abnormal segment starts at sample 105, so the
	// window of samples 100..109 straddles the join and belongs to it.
	tr := trace("..........A...", 2)
	m := manifest(
		Segment{Name: "n", Label: LabelNormal, Start: 0, End: 105},
		Segment{Name: "a", Label: LabelAbnormal, Start: 105, End: 140},
	)
	r, err := Score(m, tr)
	if err != nil {
		t.Fatal(err)
	}
	if r.Abnormal.Onsets != 1 || r.Abnormal.OnsetsAtJoin != 1 || r.Normal.Onsets != 0 {
		t.Fatalf("normal %+v, abnormal %+v", r.Normal, r.Abnormal)
	}
	if r.Segments[1].OnsetLatency != 0.5 {
		t.Fatalf("latency %v", r.Segments[1].OnsetLatency)
	}
}

func TestScoreRefusesABaselineLearnedOnAbnormalData(t *testing.T) {
	tr := trace("..........", 5)
	for name, m := range map[string]Manifest{
		"abnormal":   manifest(seg("n", LabelNormal, 0, 3), seg("a", LabelAbnormal, 3, 10)),
		"unlabelled": manifest(seg("n", LabelNormal, 0, 3), seg("n2", LabelNormal, 4, 10)),
		"too short":  manifest(seg("n", LabelNormal, 0, 3)),
	} {
		if _, err := Score(m, tr); err == nil || !strings.Contains(err.Error(), "learns") {
			t.Errorf("%s: want a refusal, got %v", name, err)
		}
	}
	if _, err := Score(manifest(seg("n", LabelNormal, 0, 10)), trace("...", 5)); err == nil {
		t.Error("a stream shorter than the learning period was scored")
	}
	m := manifest(seg("n", LabelNormal, 0, 10))
	m.SampleRate = 20
	if _, err := Score(m, tr); err == nil {
		t.Error("a sample-rate mismatch was scored")
	}
}

func TestScoreWarnsAboutUnlabelledAndMissingSamples(t *testing.T) {
	tr := trace("..........", 2)
	tr.Samples += 3 // a partial window at the end
	r, err := Score(manifest(seg("n", LabelNormal, 0, 6), seg("n2", LabelNormal, 8, 12)), tr)
	if err != nil {
		t.Fatal(err)
	}
	if r.UnlabelledWindow != 2 {
		t.Fatalf("unlabelled windows %d", r.UnlabelledWindow)
	}
	w := strings.Join(r.Warnings, "\n")
	if !strings.Contains(w, "manifest labels up to 120") || !strings.Contains(w, "last 3 samples") {
		t.Fatalf("warnings: %s", w)
	}
}
