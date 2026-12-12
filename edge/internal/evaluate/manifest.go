// Package evaluate scores the edge engine against a recording whose truth is
// known: a stream of samples plus a manifest that labels stretches of it
// normal or abnormal. It is the measuring instrument of the experiments
// (E-009 and every detector change after it): the same stream, the same
// manifest and the same engine give the same numbers, on any machine.
//
// The manifest is JSON:
//
//	{
//	  "stream": "fan-id00.pcm",          // relative to the manifest's folder
//	  "format": "pcm_s16le",             // or "jsonl"
//	  "sample_rate": 16000,
//	  "stream_sha256": "…",              // optional; checked when present
//	  "profile": "audio",                // optional; --profile overrides it
//	  "segments": [
//	    {"name": "normal/00000000.wav", "label": "normal",   "start": 0,      "end": 160000},
//	    {"name": "abnormal/00000003.wav", "label": "abnormal", "start": 160000, "end": 320000}
//	  ]
//	}
//
// start and end count samples from the start of the stream (end exclusive).
// Segments are sorted and do not overlap; a gap between them is simply not
// scored. Truth is per segment, not per sample: a segment is normal or
// abnormal as a whole (a clip of a public dataset is labelled that way).
package evaluate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Labels a segment can carry.
const (
	LabelNormal   = "normal"
	LabelAbnormal = "abnormal"
)

// Stream formats, the same names as SENSOR_INPUT.
const (
	FormatPCMS16LE = "pcm_s16le"
	FormatJSONL    = "jsonl"
)

// Segment is one labelled stretch of the stream, [Start, End) in samples.
type Segment struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Start int64  `json:"start"`
	End   int64  `json:"end"`
}

// Manifest describes a stream and the truth about it.
type Manifest struct {
	Stream       string    `json:"stream"`
	Format       string    `json:"format"`
	SampleRate   int       `json:"sample_rate"`
	StreamSHA256 string    `json:"stream_sha256,omitempty"`
	Profile      string    `json:"profile,omitempty"`
	Segments     []Segment `json:"segments"`

	// Dir is the folder of the manifest file; Stream is relative to it.
	Dir string `json:"-"`
}

// LoadManifest reads and validates a manifest file.
func LoadManifest(path string) (Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}
	m, err := ParseManifest(data)
	if err != nil {
		return Manifest{}, fmt.Errorf("%s: %w", path, err)
	}
	m.Dir = filepath.Dir(path)
	return m, nil
}

// ParseManifest decodes and validates a manifest. Unknown fields are refused,
// so a misspelt key cannot silently fall back to a default.
func ParseManifest(data []byte) (Manifest, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("manifest: %w", err)
	}
	return m, m.Validate()
}

// StreamPath is the path of the stream file.
func (m Manifest) StreamPath() string {
	if filepath.IsAbs(m.Stream) {
		return m.Stream
	}
	return filepath.Join(m.Dir, m.Stream)
}

// Validate checks that the manifest can be scored.
func (m Manifest) Validate() error {
	if m.Stream == "" {
		return errors.New("manifest: \"stream\" is missing")
	}
	if m.Format != FormatPCMS16LE && m.Format != FormatJSONL {
		return fmt.Errorf("manifest: \"format\" must be %q or %q, got %q", FormatPCMS16LE, FormatJSONL, m.Format)
	}
	if m.SampleRate <= 0 {
		return fmt.Errorf("manifest: \"sample_rate\" must be positive, got %d", m.SampleRate)
	}
	if m.StreamSHA256 != "" && !isHex64(m.StreamSHA256) {
		return errors.New("manifest: \"stream_sha256\" must be 64 hexadecimal characters")
	}
	if len(m.Segments) == 0 {
		return errors.New("manifest: no segments")
	}
	for i, s := range m.Segments {
		where := fmt.Sprintf("manifest: segment %d (%q)", i, s.Name)
		if s.Label != LabelNormal && s.Label != LabelAbnormal {
			return fmt.Errorf("%s: label must be %q or %q, got %q", where, LabelNormal, LabelAbnormal, s.Label)
		}
		if s.Start < 0 || s.End <= s.Start {
			return fmt.Errorf("%s: needs 0 <= start < end, got start %d, end %d", where, s.Start, s.End)
		}
		if i > 0 && s.Start < m.Segments[i-1].End {
			return fmt.Errorf("%s: starts at %d, before the previous segment ends (%d); segments must be sorted and must not overlap",
				where, s.Start, m.Segments[i-1].End)
		}
	}
	return nil
}

func isHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
			return false
		}
	}
	return true
}
