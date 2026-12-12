package evaluate

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"

	"github.com/casablanque-code/smart-manufacturing/edge/internal/profile"
	"github.com/casablanque-code/smart-manufacturing/edge/internal/sensor"
)

// quietRoom writes clips of a quiet room (120 Hz hum and a little noise) as
// s16le PCM; the clips listed in tone also carry a 3 kHz tone.
func quietRoom(clips int, clipSec float64, rate int, tone map[int]bool, seed int64) ([]byte, []Segment) {
	r := rand.New(rand.NewSource(seed))
	n := int(clipSec * float64(rate))
	var buf bytes.Buffer
	var segs []Segment
	for c := 0; c < clips; c++ {
		label := LabelNormal
		if tone[c] {
			label = LabelAbnormal
		}
		segs = append(segs, Segment{Name: fmt.Sprintf("clip%02d", c), Label: label, Start: int64(c * n), End: int64((c + 1) * n)})
		for i := 0; i < n; i++ {
			t := float64(c*n+i) / float64(rate)
			v := 0.02*math.Sin(2*math.Pi*120*t) + 0.004*r.NormFloat64()
			if tone[c] {
				v += 0.02 * math.Sin(2*math.Pi*3000*t)
			}
			_ = binary.Write(&buf, binary.LittleEndian, int16(v*32767))
		}
	}
	return buf.Bytes(), segs
}

func audioConfig(t *testing.T, rate int) sensor.SensorConfig {
	t.Helper()
	res, err := profile.Resolve(profile.Settings{Profile: "audio", SensorID: "eval", SampleRate: rate, Input: profile.InputPCMS16LE})
	if err != nil {
		t.Fatal(err)
	}
	return res.Sensor
}

func TestRunAndScoreSyntheticClips(t *testing.T) {
	const rate = 16000
	// Tones 80 s apart: after a 10 s tone the drift against the kept
	// reference (ADR-0012) holds the anomaly for about 40 s more, so two
	// tones closer than that make one episode, not two.
	pcm, segs := quietRoom(14, 10, rate, map[int]bool{3: true, 12: true}, 7)
	cfg := audioConfig(t, rate)
	tr, err := Run(sensor.NewPCMReader(bytes.NewReader(pcm), rate), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if want := len(pcm) / 2 / cfg.FFTWindow; tr.Windows() != want {
		t.Fatalf("windows %d, want %d", tr.Windows(), want)
	}
	m := Manifest{Stream: "x", Format: FormatPCMS16LE, SampleRate: rate, Segments: segs}
	r, err := Score(m, tr)
	if err != nil {
		t.Fatal(err)
	}
	if r.Abnormal.WithOnset != 2 {
		t.Errorf("tone clips with an onset: %d of 2", r.Abnormal.WithOnset)
	}
	if r.Normal.Onsets != 0 {
		t.Errorf("false onsets in the quiet room: %d", r.Normal.Onsets)
	}
	if r.Abnormal.MaxLatency < 0 || r.Abnormal.MaxLatency > 0.5 {
		t.Errorf("tone noticed after %.2f s", r.Abnormal.MaxLatency)
	}
	for _, o := range tr.Onsets {
		if o.Signal != "band" || o.Band != "high" {
			t.Errorf("onset driven by %s/%s, want the high band", o.Signal, o.Band)
		}
	}

	// Same input, same numbers.
	tr2, err := Run(sensor.NewPCMReader(bytes.NewReader(pcm), rate), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(tr2) != fmt.Sprint(tr) {
		t.Fatal("two runs on the same input differ")
	}
}

func TestRunReadsJSONLAndReportsReadErrors(t *testing.T) {
	cfg := sensor.DefaultSensorConfig("eval")
	var b strings.Builder
	for i := 0; i < cfg.FFTWindow*12+7; i++ {
		fmt.Fprintf(&b, "{\"t\": %g, \"value\": %g}\n", float64(i)/1000, 0.1*math.Sin(float64(i)))
	}
	tr, err := Run(sensor.NewReader(strings.NewReader(b.String())), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Windows() != 12 || tr.Samples != int64(cfg.FFTWindow*12+7) {
		t.Fatalf("windows %d, samples %d", tr.Windows(), tr.Samples)
	}
	if _, err := Run(sensor.NewReader(strings.NewReader("{\"t\":0,\"value\":1}\nnot json\n")), cfg); err == nil ||
		!strings.Contains(err.Error(), "sample 1") {
		t.Fatalf("want a read error at sample 1, got %v", err)
	}
	bad := cfg
	bad.FFTWindow = 500
	if _, err := Run(sensor.NewReader(strings.NewReader("")), bad); err == nil {
		t.Fatal("a window that is not a power of two was accepted")
	}
}
