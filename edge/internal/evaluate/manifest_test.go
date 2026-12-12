package evaluate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goodManifest = `{
  "stream": "s.pcm", "format": "pcm_s16le", "sample_rate": 16000,
  "segments": [
    {"name": "n0", "label": "normal", "start": 0, "end": 100},
    {"name": "a0", "label": "abnormal", "start": 100, "end": 200}
  ]
}`

func TestParseManifestAccepts(t *testing.T) {
	m, err := ParseManifest([]byte(goodManifest))
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Segments) != 2 || m.Segments[1].Label != LabelAbnormal || m.SampleRate != 16000 {
		t.Fatalf("parsed wrongly: %+v", m)
	}
}

func TestParseManifestRefuses(t *testing.T) {
	cases := map[string]struct{ from, to, want string }{
		"unknown field": {`"sample_rate"`, `"samplerate"`, "unknown field"},
		"format":        {`"pcm_s16le"`, `"wav"`, "format"},
		"rate":          {`16000`, `0`, "sample_rate"},
		"label":         {`"abnormal"`, `"broken"`, "label"},
		"empty":         {`"start": 100, "end": 200`, `"start": 100, "end": 100`, "start < end"},
		"overlap":       {`"start": 100, "end": 200`, `"start": 99, "end": 200`, "overlap"},
		"missing":       {`"stream": "s.pcm",`, ``, "stream"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			src := strings.Replace(goodManifest, c.from, c.to, 1)
			if src == goodManifest {
				t.Fatalf("replacement %q not applied", c.from)
			}
			_, err := ParseManifest([]byte(src))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want an error about %q, got %v", c.want, err)
			}
		})
	}
	bad := strings.Replace(goodManifest, `"sample_rate": 16000,`, `"sample_rate": 16000, "stream_sha256": "abc",`, 1)
	if _, err := ParseManifest([]byte(bad)); err == nil {
		t.Fatal("a short sha256 was accepted")
	}
	if _, err := ParseManifest([]byte(`{"stream":"s","format":"jsonl","sample_rate":1,"segments":[]}`)); err == nil {
		t.Fatal("a manifest without segments was accepted")
	}
}

func TestLoadManifestResolvesStreamPath(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "m.json")
	if err := os.WriteFile(p, []byte(goodManifest), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := LoadManifest(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := m.StreamPath(); got != filepath.Join(dir, "s.pcm") {
		t.Fatalf("stream path %q", got)
	}
}
