// Command avenge-eval scores the edge engine against a recording whose truth
// is known: a stream of samples and a manifest that labels it (see package
// internal/evaluate for the format and docs/experiments/README.md for the
// rules). It runs the same per-sensor pipeline as edge-filter, offline and
// synchronously, and prints a markdown report for an experiment record.
//
//	avenge-eval [--profile NAME] [--segments] [--json FILE] manifest.json
//
// It never reads .env: everything that decides the result is in the manifest,
// the flags and the binary, and all three are named in the report.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/casablanque-code/smart-manufacturing/edge/internal/evaluate"
	"github.com/casablanque-code/smart-manufacturing/edge/internal/profile"
	"github.com/casablanque-code/smart-manufacturing/edge/internal/sensor"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, time.Now))
}

const usage = `Usage: avenge-eval [flags] MANIFEST.json

Runs the edge engine over the stream a manifest names and scores what it says
against the manifest's labels: false onsets on normal segments, detections and
latency on abnormal ones. Prints a markdown report for an experiment record.

Flags:
  --profile NAME   engine profile (vibration, audio); overrides the manifest's
                   "profile"; default: the manifest's, else vibration
  --segments       list every segment in the report, not only those that
                   disagree with their label
  --json FILE      also write the result as JSON (for comparing runs)
  --version        print the version

The format of the manifest and the rules of scoring: docs/experiments/README.md.
`

func run(args []string, stdout, stderr io.Writer, now func() time.Time) int {
	fs := flag.NewFlagSet("avenge-eval", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }
	prof := fs.String("profile", "", "engine profile")
	perSegment := fs.Bool("segments", false, "list every segment")
	jsonOut := fs.String("json", "", "write the result as JSON to this file")
	showVersion := fs.Bool("version", false, "print the version")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, versionLine())
		return 0
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	if err := evaluateOne(fs.Arg(0), *prof, *perSegment, *jsonOut, stdout, now); err != nil {
		fmt.Fprintf(stderr, "avenge-eval: %v\n", err)
		return 1
	}
	return 0
}

func evaluateOne(manifestPath, prof string, perSegment bool, jsonOut string, stdout io.Writer, now func() time.Time) error {
	m, err := evaluate.LoadManifest(manifestPath)
	if err != nil {
		return err
	}
	if prof == "" {
		prof = m.Profile
	}
	res, err := profile.Resolve(profile.Settings{Profile: prof, SensorID: "eval", SampleRate: m.SampleRate, Input: m.Format})
	if err != nil {
		return err
	}

	manifestSum, err := fileSHA256(manifestPath)
	if err != nil {
		return err
	}
	streamPath := m.StreamPath()
	streamSum, err := fileSHA256(streamPath)
	if err != nil {
		return err
	}
	if m.StreamSHA256 != "" && m.StreamSHA256 != streamSum {
		return fmt.Errorf("%s has sha256 %s, the manifest expects %s: not the stream it describes", streamPath, streamSum, m.StreamSHA256)
	}

	f, err := os.Open(streamPath)
	if err != nil {
		return err
	}
	defer f.Close()
	var src sensor.SampleSource
	if m.Format == evaluate.FormatPCMS16LE {
		src = sensor.NewPCMReader(f, m.SampleRate)
	} else {
		src = sensor.NewReader(f)
	}
	tr, err := evaluate.Run(src, res.Sensor)
	if err != nil {
		return fmt.Errorf("%s: %w", streamPath, err)
	}
	result, err := evaluate.Score(m, tr)
	if err != nil {
		return err
	}
	result.Warnings = append(res.Warnings, result.Warnings...)

	meta := evaluate.Meta{
		Build:          versionLine(),
		Time:           now().UTC().Format("2006-01-02 15:04:05"),
		Manifest:       manifestPath,
		ManifestSHA256: manifestSum,
		Stream:         streamPath,
		StreamSHA256:   streamSum,
		Format:         m.Format,
		Profile:        res.Profile.Name,
		Config:         res.Explain(),
	}
	if jsonOut != "" {
		data, err := json.MarshalIndent(struct {
			Meta   evaluate.Meta   `json:"meta"`
			Result evaluate.Result `json:"result"`
		}{meta, result}, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(jsonOut, append(data, '\n'), 0o644); err != nil {
			return err
		}
	}
	_, err = fmt.Fprint(stdout, evaluate.Markdown(meta, result, perSegment))
	return err
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// versionLine names the build, like edge-filter --version: the numbers of an
// experiment are numbers about this binary.
func versionLine() string {
	ver, commit, modified := version, "", false
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				commit = s.Value
			case "vcs.modified":
				modified = s.Value == "true"
			}
		}
	}
	if len(commit) > 7 {
		commit = commit[:7]
	}
	out := "avenge-eval " + ver
	if commit != "" {
		out += " (commit " + commit
		if modified {
			out += ", modified"
		}
		out += ")"
	}
	return fmt.Sprintf("%s, %s/%s, %s", out, runtime.GOOS, runtime.GOARCH, runtime.Version())
}
