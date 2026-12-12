package evaluate

import (
	"fmt"
	"strings"
)

// Meta is what a report says about the run itself.
type Meta struct {
	Build          string `json:"build"`
	Time           string `json:"time_utc"`
	Manifest       string `json:"manifest"`
	ManifestSHA256 string `json:"manifest_sha256"`
	Stream         string `json:"stream"`
	StreamSHA256   string `json:"stream_sha256"`
	Format         string `json:"format"`
	Profile        string `json:"profile"`
	Config         string `json:"config"` // the engine's --explain box
}

// Markdown renders the report to paste into an experiment record. With
// perSegment, every segment gets a row; otherwise only segments that
// disagree with their label (false onsets, missed faults) are listed.
func Markdown(meta Meta, r Result, perSegment bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Evaluation report\n\n")
	fmt.Fprintf(&b, "- build: %s\n", meta.Build)
	fmt.Fprintf(&b, "- time (UTC): %s\n", meta.Time)
	fmt.Fprintf(&b, "- manifest: %s (sha256 %s)\n", meta.Manifest, meta.ManifestSHA256)
	fmt.Fprintf(&b, "- stream: %s (%s, sha256 %s)\n", meta.Stream, meta.Format, meta.StreamSHA256)
	fmt.Fprintf(&b, "- engine: profile %s, run offline and synchronously (no `.env`, no MQTT, no dropped samples)\n", meta.Profile)
	fmt.Fprintf(&b, "\nConfiguration:\n\n```text\n%s```\n\n", meta.Config)

	sec := func(w int) float64 { return float64(int64(w)*int64(r.WindowSize)) / float64(r.SampleRate) }
	fmt.Fprintf(&b, "Stream: %d samples, %d windows of %d samples (%.1f s). The first %d windows (%.1f s) are learned as normal and not scored.",
		r.Samples, r.Windows, r.WindowSize, sec(r.Windows), r.LearningWindows, sec(r.LearningWindows))
	if r.UnlabelledWindow > 0 {
		fmt.Fprintf(&b, " %d scored windows fall in no segment.", r.UnlabelledWindow)
	}
	fmt.Fprintf(&b, "\n\n")

	n, a := r.Normal, r.Abnormal
	fmt.Fprintf(&b, "| | normal | abnormal |\n|---|---|---|\n")
	fmt.Fprintf(&b, "| segments scored | %d | %d |\n", n.Segments, a.Segments)
	fmt.Fprintf(&b, "| duration scored | %s | %s |\n", hms(n.Seconds), hms(a.Seconds))
	fmt.Fprintf(&b, "| onsets (of which on a join) | %d (%d) | %d (%d) |\n", n.Onsets, n.OnsetsAtJoin, a.Onsets, a.OnsetsAtJoin)
	fmt.Fprintf(&b, "| onsets per hour | %.1f | %.1f |\n", n.OnsetsPerHour, a.OnsetsPerHour)
	fmt.Fprintf(&b, "| segments with an onset inside | %s | %s |\n", frac(n.WithOnset, n.Segments), frac(a.WithOnset, a.Segments))
	fmt.Fprintf(&b, "| segments with any window in anomaly | %s | %s |\n", frac(n.WithAnomaly, n.Segments), frac(a.WithAnomaly, a.Segments))
	fmt.Fprintf(&b, "| segments entered already in anomaly | %d | %d |\n", n.EnteredInAnomaly, a.EnteredInAnomaly)
	fmt.Fprintf(&b, "| windows in anomaly | %s | %s |\n", frac(n.AnomalyWindows, n.Windows), frac(a.AnomalyWindows, a.Windows))
	fmt.Fprintf(&b, "| onset latency, median / max | %s / %s | %s / %s |\n\n",
		lat(n.MedianLatency), lat(n.MaxLatency), lat(a.MedianLatency), lat(a.MaxLatency))
	fmt.Fprintf(&b, "On normal segments an onset is a false alarm; on abnormal segments \"with an onset inside\" is the detection count. A segment entered already in anomaly carries the state of the segment before it, so it can be in anomaly without an onset of its own.\n")

	var rows []SegmentResult
	for _, s := range r.Segments {
		disagrees := (s.Label == LabelNormal && s.Onsets > 0) || (s.Label == LabelAbnormal && s.Onsets == 0 && !s.Learning)
		if perSegment || disagrees {
			rows = append(rows, s)
		}
	}
	if len(rows) > 0 {
		title := "Segments that disagree with their label"
		if perSegment {
			title = "Segments"
		}
		fmt.Fprintf(&b, "\n### %s\n\n| segment | label | from (s) | windows | in anomaly | onsets (join) | entered in anomaly | first onset after |\n|---|---|---|---|---|---|---|---|\n", title)
		for _, s := range rows {
			if s.Learning {
				fmt.Fprintf(&b, "| %s | %s | %.1f | learning | | | | |\n", s.Name, s.Label, float64(s.Start)/float64(r.SampleRate))
				continue
			}
			fmt.Fprintf(&b, "| %s | %s | %.1f | %d | %d | %d (%d) | %s | %s |\n",
				s.Name, s.Label, float64(s.Start)/float64(r.SampleRate), s.Windows, s.AnomalyWindows,
				s.Onsets, s.OnsetsAtJoin, yesNo(s.EnteredInAnomaly), lat(s.OnsetLatency))
		}
	}
	for _, w := range r.Warnings {
		fmt.Fprintf(&b, "\nwarning: %s\n", w)
	}
	return b.String()
}

func frac(k, n int) string {
	if n == 0 {
		return "-"
	}
	return fmt.Sprintf("%d/%d (%.0f%%)", k, n, 100*float64(k)/float64(n))
}

func lat(s float64) string {
	if s < 0 {
		return "-"
	}
	return fmt.Sprintf("%.2f s", s)
}

func hms(s float64) string {
	if s >= 3600 {
		return fmt.Sprintf("%.2f h", s/3600)
	}
	if s >= 60 {
		return fmt.Sprintf("%.1f min", s/60)
	}
	return fmt.Sprintf("%.1f s", s)
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
