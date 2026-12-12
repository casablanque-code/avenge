package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var fixed = func() time.Time { return time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC) }

// writeFixture writes 4 clips of 10 s of a quiet room at 16 kHz, the third
// with a 3 kHz tone, and a manifest for them. It returns the manifest path.
func writeFixture(t *testing.T, sha string) string {
	t.Helper()
	const rate, n = 16000, 160000
	r := rand.New(rand.NewSource(3))
	var pcm bytes.Buffer
	var segs []string
	for c := 0; c < 4; c++ {
		label := "normal"
		if c == 2 {
			label = "abnormal"
		}
		segs = append(segs, fmt.Sprintf(`{"name":"clip%d","label":%q,"start":%d,"end":%d}`, c, label, c*n, (c+1)*n))
		for i := 0; i < n; i++ {
			tt := float64(c*n+i) / rate
			v := 0.02*math.Sin(2*math.Pi*120*tt) + 0.004*r.NormFloat64()
			if c == 2 {
				v += 0.02 * math.Sin(2*math.Pi*3000*tt)
			}
			_ = binary.Write(&pcm, binary.LittleEndian, int16(v*32767))
		}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "room.pcm"), pcm.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if sha == "" {
		s := sha256.Sum256(pcm.Bytes())
		sha = hex.EncodeToString(s[:])
	}
	man := fmt.Sprintf(`{"stream":"room.pcm","format":"pcm_s16le","sample_rate":16000,"profile":"audio","stream_sha256":%q,"segments":[%s]}`,
		sha, strings.Join(segs, ","))
	p := filepath.Join(dir, "room.json")
	if err := os.WriteFile(p, []byte(man), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestEvaluateReportsAndWritesJSON(t *testing.T) {
	man := writeFixture(t, "")
	jsonPath := filepath.Join(t.TempDir(), "out.json")
	var out, errOut bytes.Buffer
	if code := run([]string{"--segments", "--json", jsonPath, man}, &out, &errOut, fixed); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	report := out.String()
	for _, want := range []string{
		"## Evaluation report",
		"time (UTC): 2026-12-12 10:00:00",
		"profile audio",
		"| segments with an onset inside | 0/2 (0%) | 1/1 (100%) |",
		"| clip0 | normal | 0.0 | learning |",
		"| clip2 | abnormal | 20.0 |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
	var got struct {
		Result struct {
			Abnormal struct {
				WithOnset int `json:"with_onset"`
			} `json:"abnormal"`
		} `json:"result"`
	}
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &got); err != nil || got.Result.Abnormal.WithOnset != 1 {
		t.Fatalf("json: %v %s", err, data)
	}
}

func TestEvaluateRefusesAStreamWithTheWrongChecksum(t *testing.T) {
	man := writeFixture(t, strings.Repeat("0", 64))
	var out, errOut bytes.Buffer
	if code := run([]string{man}, &out, &errOut, fixed); code != 1 || !strings.Contains(errOut.String(), "not the stream it describes") {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
}

func TestUsageAndVersion(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut, fixed); code != 2 || !strings.Contains(errOut.String(), "Usage: avenge-eval") {
		t.Fatalf("no arguments: exit %d, %s", code, errOut.String())
	}
	out.Reset()
	if code := run([]string{"--version"}, &out, &errOut, fixed); code != 0 || !strings.HasPrefix(out.String(), "avenge-eval ") {
		t.Fatalf("--version: exit %d, %q", code, out.String())
	}
	if code := run([]string{"--profile", "nope", writeFixture(t, "")}, &out, &errOut, fixed); code != 1 ||
		!strings.Contains(errOut.String(), "unknown SENSOR_PROFILE") {
		t.Fatalf("bad profile: exit %d, %s", code, errOut.String())
	}
}
