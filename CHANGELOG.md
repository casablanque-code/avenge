# Changelog

All notable changes to this project are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). While the major version is 0, a minor release may contain breaking changes; they are marked **Breaking**.

Entries for 0.1.0 to 0.2.4 were reconstructed from the git history and the contents of each tag. Release notes on GitHub are taken from the matching section of this file.

## [Unreleased]

### Added

- `docs/experiments/E-009-public-datasets.md`: plan to run the engine on public recordings with known faults (MIMII sound, NASA IMS bearing vibration), with the pass line and the predictions written before any data is touched; new evidence level `P` and hypothesis H9 in `docs/RESEARCH.md`. Planned only; nothing has been downloaded or run.
- **`avenge-eval`, the scorer of experiments** ([ADR-0011](docs/adr/0011-score-the-detector-offline-against-labelled-segments.md)): runs the engine over a recording whose truth is known (a stream plus a JSON manifest of `normal` and `abnormal` segments) and prints a markdown report for an experiment record: false onsets per hour on normal segments, abnormal segments with an onset, segments entered already in anomaly, onsets on joins between clips, latency, and with `--json` the same as JSON for comparing runs. It runs the same per-sensor pipeline as `edge-filter`, offline and synchronously (no `.env`, no MQTT, nothing dropped), checks the stream against the manifest's SHA-256, refuses a run whose learning period is not wholly normal, and cross-checks its counts with the engine's. The rules of scoring are in `docs/experiments/README.md`. A research tool: built from source (`go build ./cmd/avenge-eval`), not in the release archives. Tested on hand-made traces and synthetic clips; not yet run on a public dataset.
- `docs/experiments/E-010-gradual-fault.md`: plan, pass line and predictions for a fault that grows over 10 s to 1 h on a model of the reference sensor (1 g of gravity on the axis, mg-level vibration, sensor noise and quantisation); hypothesis H10 in `docs/RESEARCH.md`. Written before the harness and before any run. Run 1 (harness `TestExperimentGradualFault`, skipped unless `AVENGE_EXPERIMENT=gradual-fault`): **H10 not supported**. Steps are seen in the first window, a ramp of a minute or longer is absorbed by the baseline, the RMS detector does not react to vibration on an axis carrying 1 g, and a steady signal with nothing wrong raises 17 to 21 onsets per hour. Recorded in `docs/RESEARCH.md` (known limits) and `docs/LAB-NOTES.md`; the engine is unchanged.
- `docs/experiments/E-011-false-alarms.md`: the false-alarm pass line (at most one onset in ten hours of a steady vibration model, quiet room and steady ambient sound) and predictions, written before the harness and before any detector change; hypothesis H11 in `docs/RESEARCH.md`. Run 1 (harness `TestExperimentFalseAlarms`, skipped unless `AVENGE_EXPERIMENT=false-alarms`): the vibration profile raises 17.5 false onsets per hour on a steady model of the reference sensor, all from the frequency bands (with or without gravity), most from the 0-50 Hz band, which holds only noise; the audio profile raised none in 20 hours. **H11 not supported** for vibration. The engine is unchanged.
- `docs/experiments/E-012-false-alarm-causes.md`: plan to find which setting of the vibration profile produces its false alarms (baseline time constant, thresholds, band width; one at a time, plus one audio-like combination), each measured for false alarms and for detection; decision rule and predictions written before the harness. Run 1 (harness `TestExperimentFalseAlarmCauses`, skipped unless `AVENGE_EXPERIMENT=false-alarm-causes`): raising the thresholds to 5.0 / 5.5 sigma alone cuts the false alarms 44-fold (17.5 to 0.4 per hour) and loses most 10 s ramps; a 30 s baseline time constant is the only setting that improves both, to 2.1 per hour and all 10 s ramps; no variant passes E-011's line and keeps detection. The engine's defaults are unchanged.
- `docs/experiments/E-013-spread-learns-drift.md`: plan to find whether a slow fault is absorbed by the band detector's spread or by its mean, with pass line and predictions written before the harness. Run 1 (harness `TestExperimentSpreadLearnsDrift`, skipped unless `AVENGE_EXPERIMENT=spread-drift`): over 10 minutes and an hour the band detector's mean follows the fault and the deviation left is a fraction of a sigma; the spread learns the drift only for a one-minute ramp. A slow fault can only be seen against a reference that does not follow the signal.
- **ADR-0012: a baseline that does not learn the fault** (accepted, see Changed). Candidates built from the measurements of E-010 to E-013 (a steadier fast detector with a difference-based spread, persistence of 3 windows, a reference per channel kept from the first 20 s with a 1.5x drift ratio, RMS without the DC part) and the rule that chooses between them, fixed before implementation; `docs/experiments/E-014-detector-candidates.md` is the measurement.
- **Detector options of ADR-0012**, off by default (the engine's behaviour is unchanged): `SpreadFromDiffs`, `Persist`, `Reference` (a level kept from the first windows, with a drift ratio and hysteresis) on `anomaly.Config` and `anomaly.BandConfig`, and on `sensor.SensorConfig` together with `RMSWithoutDC`. A channel in drift puts the worker in anomaly with the new signal value `drift`, naming the band. With persistence, windows above the threshold that are still being counted do not update the baseline. Not reachable from the profiles or the command line yet.
- E-014 runs 1 and 2 (harness `TestExperimentDetectorCandidates`, skipped unless `AVENGE_EXPERIMENT=detector-candidates`): no candidate qualifies. K3 (30 s time constant, difference-based spread, persistence of 3, kept reference) has no false alarm in 10 hours on the vibration model and detects every ramp up to an hour, but the difference-based spread raises 10,725 false onsets in 10 hours on an audio background whose level wanders. Run 2: K5, the same without that spread, qualifies on every line.
- `sensor.NewOfflineWorker` and `SensorWorker.Ingest`: the per-sensor pipeline driven from one goroutine, for offline evaluation.

### Changed

- **Both profiles use the detector of ADR-0012** (candidate K5 of E-014): a baseline time constant of 30 s (vibration was 3.2 s), an anomaly needs 3 windows in a row above the threshold, and every channel is also compared with a reference kept from the first 20 s, raising an anomaly with signal `drift` when its level reaches 1.5 times the reference (clears below 1.25 times). On the models: false alarms on a steady vibration signal from 17.5 per hour to none in 10 hours (E-011 run 2); every fault ramp from 10 s to an hour detected, where before nothing slower than about 10 s was (E-010 run 2). Costs: onsets come two windows later (0.64 s for vibration at 1,600 Hz, 0.13 s for sound); after a short loud event the state stays in anomaly for about 40 s; the reference is never relearned until a restart. `--explain` shows the persistence and the reference. `sensor.DefaultSensorConfig` keeps the options off. `dominant_signal` in ClickHouse can now be `drift`.

### Fixed

- CI never ran the tests in `edge/cmd/` (the `--help` and `.env.example` drift check, recording, the run report, the whole `avenge` wizard): the test step covered `./internal/...` only, while `docs/TESTING.md` listed those tests as CI checks. A new step runs `go test -race ./cmd/...`.
- The simulator stopped starting in CI once the runners moved to Python 3.14: `firmware-sim/inspect.py` replaced the standard `inspect` module for every script in its folder, and 3.14's `argparse` imports it. Every job that feeds the simulator into the engine (image smoke test, end-to-end) failed. The file is now `firmware-sim/show_signal.py`, and `tests/lint/repo-checks.sh` fails on any tracked Python file named like a standard library module.

## [0.5.1] - 2026-11-09

### Added

- `tests/lint/repo-checks.sh` now checks the sensor firmware (`firmware/ADXL345/adxl345.ino`) against the engine: its sample rate against its own data-rate register and against `edge/.env.example`, its baud rate against the engine's default, the `0xAA` start marker on both sides. The docs now say the firmware is in the repository and that nobody here has run it on a board yet.

### Fixed

- `avenge edge setup` run inside `core/` wrote the sensor settings into `core/.env`; it (and `avenge doctor edge`) now refuses a core directory or a core `.env` and says where to run it. Found by running the 0.5.0 binary, not by a test.
- After `avenge edge setup` the "Run it" line includes `cd <folder> &&` when the shell is not in the folder of the `.env`: `edge-filter` reads `.env` from where it is started, not from where its binary lies.

## [0.5.0] - 2026-11-09

### Added

- **`avenge`, the setup wizard and doctor** (ADR-0010), a second binary in every release archive next to `edge-filter`:
  - `avenge core setup` asks the bind address (offers the LAN addresses it finds, `0.0.0.0` in WSL) and the Grafana password, generates the five service passwords (24 characters), writes `core/.env` with mode 0600 (the old file is kept as `.env.bak-<time>`), offers to start the core and prints a pairing code. `avenge core pair` prints the code again.
  - `avenge edge setup` asks sensor or microphone; for a serial ADXL345 it lists the devices, can measure the real sample rate for 5 s (proposes 1600 and the other standard rates), for a microphone it lists the devices and writes the value that works; takes the pairing code (or the address by hand), writes `.env`, checks the link to the core and ends with a 15 s trial run of `edge-filter --no-mqtt`.
  - `avenge doctor [core|edge]` checks containers, the broker login as an edge device does it, rows arriving in ClickHouse, Grafana, the edge `.env`, the sensor or microphone and the link, and says where a connection stops (name, route and the interface it takes, port, MQTT, login).
  - Re-running a command shows the current values; every question has a flag, `--yes` never prompts, without a terminal and without `--yes` a command stops with a message.
  - Status: unit tested with fakes. Not yet run on clean machines.
- New internal packages used by it: `envedit` (change `.env` values in place), `prompt`, `pairing`, `probe`, `netinfo`.

### Changed

- Release archives now hold `avenge` next to `edge-filter`; `tools/build-binaries.sh` builds and self-tests both.

- `docs/OPERATIONS.md`: troubleshooting row for `dial tcp ...:1883: i/o timeout` (what to run on both machines) and a short note on running the core inside WSL2.

## [0.4.0] - 2026-11-08

### Added

- Release binaries: every release now carries static `edge-filter` archives for Linux (amd64, arm64, armv7), Windows (amd64) and macOS (arm64, amd64), with `SHA256SUMS`, next to the image. `tools/build-binaries.sh` builds them (reproducibly: the same commit and Go give identical files) and runs on every pull request, so a broken build shows before a tag.
- `tools/release.sh`: `prepare X.Y.Z` does the three CHANGELOG edits of a release (rename `[Unreleased]`, keep a fresh one, fix the link lines) and refuses an empty `[Unreleased]`; `check vX.Y.Z` runs, locally, what the Release workflow checks.
- `docs/RELEASING.md` (the whole procedure, version numbers, what to do when a run fails), a `Docs` workflow that runs the repository checks on Markdown-only pushes to `main`, and a LAB-NOTES entry about the half-made 0.3.1.
- **Data retention is one setting.** `RETENTION_DAYS` in `core/.env` (default 30, 1 to 3650) sets how long `iot.telemetry`, `iot.anomaly_events` and `iot.telemetry_1m` keep their rows; the raw landing table keeps at most 7 days, and ClickHouse's own log tables (query, trace, metric and text logs) now expire after a week, which they never did before. `clickhouse-init` applies the value on every `up -d`, the preflight rejects anything that is not a whole number of days, and the end-to-end test checks the TTLs. Experiment E-008 (planned) will measure the plateau.

### Changed

- **Retention defaults changed:** anomaly events are kept 30 days instead of 90, and the per-minute aggregates 30 days instead of forever. After upgrading, rows older than that are deleted at the next merge; set `RETENTION_DAYS=90` first to keep events as long as before.

### Fixed

- `edge-filter --list-audio` now prints the values to put into `AUDIO_DEVICE` (on Linux `plughw:CARD=<id>,DEV=<n>`, the same as `plughw:<card>,<n>`; the dshow name on Windows; the index on macOS), and a whole line pasted from the list is refused with the right value named. The old footer ("a name or number from this list") led to exactly that mistake.

## [0.3.1] - 2026-11-07

### Added

- `docs/experiments/E-007-living-room-model.md` with its harness (`TestExperimentLivingRoom`, skipped unless `AVENGE_EXPERIMENT=living-room`): a lasting change in the sound is never absorbed by the engine, loud bursts on a TV-like background are reported nearly one for one, a constant TV-like background gives a few false onsets.
- The plan of E-004 is now staged (Linux first), has a versioned pass line, registered predictions and a step-by-step protocol; README of the experiments gained E-007.

### Changed

- `edge-filter --list-audio` says plainly when the machine has no audio input devices (a server or a virtual machine) and exits with status 1; `--explain` and `--report` say "from the microphone" instead of "on stdin" when `SENSOR_SOURCE=mic`.
- Documentation states what the tool is for (steady machine sounds), that it does not relearn while in anomaly, and that nothing beyond the first 10 seconds calibrates it.

## [0.3.0] - 2026-11-06

This release adds sound next to vibration, makes the engine honest about its own configuration, and starts the research record. It contains breaking changes: read the upgrade notes first.

### Upgrade notes from 0.2.x

1. **Serial input needs a sample rate.** With `SERIAL_INTERFACE` set, `SENSOR_SAMPLE_RATE` is now required and the engine refuses to start without it. Set the real rate of your sensor in Hz (the reference setup, an ADXL345, runs at 1600).
2. **Check your `edge/.env`.** Older examples had `SENSOR_SAMPLE_RATE=1600` switched on. With the 1000 Hz simulator, or with sound, that value is wrong; the engine now says so in a box after about 12 seconds. Comment the line out unless your source really runs at 1600 Hz.
3. **Upgrade the edge and the core together.** Anomaly messages carry two new fields, `dominant_signal` and `band`. Run `docker compose -f core/compose.yaml up -d` once: `clickhouse-init` adds the columns to `iot.anomaly_events` and recreates the parsing view; older rows keep empty values.
4. **`onset` and `clear` mean something slightly different.** They now follow one combined anomaly state (the RMS detector or any frequency band), and telemetry `is_anomaly` is that same state. Severity changes inside an anomaly are no longer events.
5. **Console output changed**: `win N` is a real window number and the summary at the end counts windows, not events.

### Added

- Signal profiles: `SENSOR_PROFILE=vibration|audio` fills in the window length, frequency bands, thresholds, baseline time constant and telemetry cadence for the kind of signal, so nothing else needs tuning. `vibration` (the default) equals the previous built-in values exactly; the output on a replayed signal is byte-identical to the previous version. `audio` is a first approximation calibrated on synthetic sound.
- `edge-filter --explain` prints what the chosen profile resolves to (sample rate, window, bin width, baseline, telemetry cadence, thresholds, bands) in a box, with warnings for settings that cannot work, such as a band above the Nyquist frequency.
- Raw PCM input for sound: `SENSOR_INPUT=pcm_s16le` (the audio default) reads 16-bit little-endian mono PCM from stdin, for example `arecord -q -f S16_LE -r 16000 -c 1 -t raw | edge-filter`.
- Simulator audio profile: `signal_generator.py --profile audio` (hum, drifting noise, a 2.5 kHz tone as the anomaly) with `--format pcm|wav|jsonl`, so a WAV file can be played through a speaker, and `--profile`, `--format` and `--seed` accepted after the sub-command.
- `edge-filter --help` lists every flag and every `.env` setting with defaults and examples; a test fails when `edge/.env.example` and the help drift apart.
- `SENSOR_SOURCE=mic` records the microphone from `edge/.env` on Linux (`arecord`), macOS and Windows (`ffmpeg`), at the profile's sample rate, and implies the audio profile. `AUDIO_DEVICE` picks the device, `edge-filter --list-audio` lists them, and `--explain` shows the exact capture command. The engine stops the capture command on exit and reports it if it fails. The Linux path is tested end to end with a stand-in `arecord`; the macOS and Windows commands are tested only as command lines and still need a run on real hardware. See `docs/OPERATIONS.md`, including how to switch off AGC and noise suppression before measuring.
- Reproducibility tools in `edge-filter`: `--version` (version, commit, platform), `--report` (a markdown block for an experiment record: build, platform, time, input, resolved configuration, nothing secret), `--input FILE` (read samples from a file, the portable replay on Windows too) and `--record FILE` (save the raw PCM input to a new file; off by default, local only, never overwrites; see the amendment to ADR-0007). A recorded run replays to identical output.
- The Docker image and the release workflow stamp the release tag into the binary, so `edge-filter --version` inside the image reports it.
- Documentation for Windows and macOS (building, running, PowerShell and binary data), a reproducibility section in `docs/experiments/README.md` (environment recipes for Linux and Windows) and a concrete protocol for E-004 (the laptop microphone test) with a proposed pass line.
- Research documentation: `docs/RESEARCH.md` (hypotheses with an honest status, the evidence boundary), `docs/LAB-NOTES.md` (what went wrong and what it taught us), `docs/experiments/` (rules, template, E-001 to E-006; E-002 and E-003 have a first run), `docs/adr/` (nine decision records, written retrospectively), and `docs/README.md` (documentation map, repository layout, data schema).
- `TestPayloadsCarryNoRawSignal`: the published messages must be flat, small, and limited to an allowlist of fields, so a waveform cannot reach a payload unnoticed.
- Experiment harness `TestExperimentToneSweep` (skipped unless `AVENGE_EXPERIMENT=tone-sweep`); it prints the table recorded in `docs/experiments/E-002-tone-sweep.md`.
- Sample-rate check: the engine measures how fast samples really arrive and prints `rate check: ... - ok` after about 12 seconds, or a warning when the rate differs from `SENSOR_SAMPLE_RATE` by more than 5% (wrong `arecord -r`, wrong firmware rate). Replays are recognised and skipped. See `docs/OPERATIONS.md`.
- Tests: profile resolution and validation, the PCM reader, and behaviour of the audio profile on synthetic sound (no false onsets, no warning churn, a fading-in tone is detected); a CI smoke test replays sound through the edge image.

- Allocation guards: tests that fail if the per-window path allocates again, a dedicated CI step that runs them without the race detector, and a `BenchmarkIngestWindowNoFlush` benchmark.
- `CHANGELOG.md`. Release notes are now generated from it, a tag without a changelog section fails the release before anything is published, and `tests/lint/repo-checks.sh` validates its structure.

### Changed

- The README is reduced to what the project is, the idea, and how to run it; the status checklist, layout, data schema and stack moved to `docs/README.md` and the research documents. `tests/lint/repo-checks.sh` now also checks documents in `docs/` subfolders.
- Documentation no longer refers to sensor firmware as part of the repository: it is not, and the reference sensor setup (an ADXL345 at 1600 Hz) is described as such.
- The sample-rate mismatch warning is a box printed at the first measurement, and the end-of-run summary states the outcome of the rate check (`ok`, `MISMATCH`, `replay`, `not measured`) and shows the real run time next to the sample count (`38.9 s at 1600 Hz` versus `Real time: 62.0 s`). A wrong rate is no longer easy to miss.
- **Upgrade note:** an `edge/.env` copied from an older `edge/.env.example` still has `SENSOR_SAMPLE_RATE=1600` switched on. Comment it out (simulator, sound) or leave it only if your source really runs at 1600 Hz.
- **Anomaly events follow the combined state.** `onset` and `clear` are now published when the RMS detector or any band detector enters or leaves anomaly, not when the RMS detector alone changes. A tonal anomaly that barely moves the RMS now produces an onset; before, it showed up only in the 10-second telemetry and its transitions were published as `clear`. Severity changes during an anomaly are no longer events. Telemetry `is_anomaly` is the same combined state (it used to mean "severity above normal", which flapped near the warning threshold).
- Anomaly messages and `iot.anomaly_events` carry `dominant_signal` and `band`; the Grafana table shows them as `source`. Existing databases are migrated by `clickhouse-init` (see `docs/OPERATIONS.md`); run the edge and core of the same version.
- Console `win N` is now the real window number of the event (it used to count printed events), and the end summary reports processed windows and windows above warning level; it used to count events as windows (9 "windows" for 60 s of sound). Output of a replayed signal therefore differs from the previous version in these two places only.
- MQTT timestamps are taken when the window completes in the worker, not when the event is published.
- **Breaking:** a serial interface (`SERIAL_INTERFACE`) now requires `SENSOR_SAMPLE_RATE` and exits with an error without it. `edge/.env.example` ships the line commented out and `edge/compose.yaml` no longer defaults it to 1600, so a copied example can no longer start with a guessed rate. Set `SENSOR_SAMPLE_RATE=1600` for the ADXL345 firmware.
- For raw PCM input, a `SENSOR_SAMPLE_RATE` that differs from the profile default produces a warning, and `--explain` states the rate the capture command must use.
- `--explain` no longer prints the start-up banner before the box.
- The combined score uses the detectors' thresholds instead of fixed 2.5 and 3.5 (identical for the default configuration), so profiles with other thresholds classify consistently. `anomaly.Config` gained `Alpha`, the baseline adaptation factor that was a hard-coded 0.1 (zero keeps 0.1), and `SensorConfig` gained optional `Bands`, `BandMinStdDev` and `BaselineAlpha`.
- The edge engine's per-window path (ring buffer, FFT, both detectors, scoring) no longer allocates after initialization: 0 allocations per window instead of 2 (about 10.6 KB), measured on amd64 with Go 1.22. Output is byte-identical to the previous version on a replayed signal with two faults. A window that emits an event still allocates the event and a copy of the band states, because they are handed to another goroutine. New APIs: `filter.SDTInto`, `BandDetector.Update` and `BandDetector.Bands`; `SDT` and `IngestSpectrum` behave as before.
- SDT and worker buffers are preallocated for at most 64 windows; a longer flush interval grows them once and reuses them.
- Documentation claims narrowed to what is tested: "zero-heap-allocation hot path" became "allocation-free per-window processing", and the unmeasured "scalable to thousands of sensor streams" was removed. The README technology table no longer lists component versions; `core/compose.yaml` is the source of truth.

### Fixed

- `CLEAR` events without a preceding `ANOMALY` (severity downgrades of the RMS detector were published as `clear`).
- README and `docs/OPERATIONS.md` did not mention that serial input needs `SENSOR_SAMPLE_RATE`; the old `edge/.env.example` pre-set 1600 Hz, which shifted all frequencies when it was used with the 1000 Hz simulator.
- Documentation said telemetry carried SDT turning points; it carries only the compression ratio, the compressed points are not transmitted. The description of band scoring said "weighted", but the larger of the RMS and band z-scores decides; the claim that bands detect bearing defects, imbalance and misalignment now says they are symptoms, not diagnoses.

## [0.2.4] - 2026-11-02

### Added

- One-command start: `docker compose up -d` is the only step. `preflight` rejects missing, `changeme` and non-alphanumeric passwords with a readable message; Mosquitto builds its password file from `.env` at every start; `clickhouse-init` applies the schema idempotently once ClickHouse is healthy; `depends_on` orders everything else. Changing a password is: edit `.env`, run `up -d`.
- CI pipeline with a single required check, `ci-ok`: Go formatting, vet, build and `test -race` with a coverage floor on the toolchain from `go.mod` and on stable Go; cross-build and vet for `linux/arm64`, `darwin/arm64` and `windows/amd64`; `govulncheck`; compose resolution, `yamllint`, `shellcheck`, `hadolint`, `actionlint` and dashboard JSON checks; edge image build, non-root check and smoke test; secret scan with `gitleaks` over the full history.
- End-to-end test of the whole stack (`tests/e2e/run.sh`): startup, network exposure, MQTT authentication and ACL, ClickHouse least privilege, the data path from a seeded simulator to ClickHouse, Grafana datasource health and password rotation.
- Release gating: a tag runs the full CI on the tagged commit, must be on `main`, and publishes a multi-architecture image (`linux/amd64`, `linux/arm64`) with provenance and SBOM. `latest` moves only for stable tags; tags with a suffix are pre-releases.
- Dependabot for GitHub Actions (pinned by commit SHA), the edge Docker base image, the core compose images and the docs checker.
- `tests/lint/repo-checks.sh`: every required `.env` variable is documented in `.env.example`, no secret-bearing file is tracked, and every path and link mentioned in the docs exists.
- Documentation: `docs/ARCHITECTURE.md` (eight Mermaid diagrams, parsed in CI), `docs/TESTING.md`, and in `docs/OPERATIONS.md` the account table, secret rotation and data retention.
- A stub for the serial reader on non-Linux platforms, so the module builds on macOS and Windows (serial input stays Linux-only; use stdin there).
- Tests for the broker address helper (IPv4, hostname, IPv6).
- `LICENSE` (GPL-3.0).

### Changed

- **Breaking:** `core/clickhouse/init.sh` and `core/mosquitto/gen-passwd.sh` are gone; their work is automatic. Passwords must be alphanumeric and not `changeme`, or startup stops at `preflight`.
- Go 1.22 to 1.27 (`edge/Dockerfile`, `edge/go.mod`); Grafana 10.4.2 to 13.3.0; ClickHouse 24.3 to 26.10; Telegraf 1.30 to 1.40; Alpine 3.20 to 3.24. CI passes on fresh volumes. Upgrading existing ClickHouse and Grafana data volumes across these major versions was not tested; back them up first.
- The broker address is built with `net.JoinHostPort`, which handles IPv6.
- `govulncheck` runs at `@latest`; the pinned version panicked on Go 1.27.

### Fixed

- `final_score` and `dominant_signal` were published by the edge and parsed by ClickHouse, but Telegraf did not forward them, so both columns were always empty. They are stored now, and the e2e test checks it.
- `iot.telemetry_raw` grew without bound; it now expires after 7 days (a `received_at` column and a TTL, applied to existing databases as well).
- The module did not build on macOS and Windows (`undefined: sensor.OpenSerialReader`).

### Removed

- `core/clickhouse/init.sh` and `core/mosquitto/gen-passwd.sh`.

### Security

- The hashed MQTT password file `core/mosquitto/config/passwd` was committed in `6562d94` and removed in `805024d`; the hashes remain in the history. Rotate `MQTT_EDGE_PASSWORD` and `MQTT_TELEGRAF_PASSWORD`. The file is gitignored again and CI fails if it, a `.env` file or key material is tracked.

## [0.2.3] - 2026-10-31

### Added

- MQTT authentication and per-user ACL: anonymous access is refused; `edge` may only publish to `sm/telemetry/#` and `sm/anomaly/#`, `telegraf` may only read them. The edge MQTT client sends `MQTT_USER` and `MQTT_PASSWORD`.
- ClickHouse least-privilege accounts: `telegraf` can only insert into `iot.telemetry_raw`, `grafana` is read-only. Materialized views run with `SQL SECURITY DEFINER`.
- Caddy reverse proxy: Grafana is served at `http://grafana.localhost`.
- Helper scripts `core/mosquitto/gen-passwd.sh` and `core/clickhouse/init.sh` (removed in 0.2.4).
- Go benchmarks for the FFT processor, SDT, both detectors and the worker pipeline; `--seed` for the simulator, so runs are reproducible.
- `docs/OPERATIONS.md`; a refreshed `docs/DOC.md`.

### Changed

- **Breaking:** MQTT requires credentials, and the core `.env` needs the new password variables (see `core/.env.example`).
- **Breaking:** ClickHouse (8123, 9000) is bound to localhost, Grafana no longer publishes port 3000, the MQTT WebSocket listener (9001) is removed, and port 1883 is bound to `MQTT_BIND` (default `127.0.0.1`; set it to the LAN address so edge devices can connect).
- `edge/docker-compose.yml` is now `edge/compose.yaml`.

### Fixed

- Offline replay (`signal_generator.py batch | edge-filter --no-mqtt`) dropped most of the input (74% in a measured run) because the worker's input was never blocking. Replayed input now applies backpressure (`Manager.SendBlocking`); live sources still drop on overflow.

### Removed

- `docs/run.txt` and the committed `firmware-sim/__pycache__`.

## [0.2.2] - 2026-10-27

### Changed

- `core/docker-compose.yml` renamed to `core/compose.yaml` (no content change).

## [0.2.1] - 2026-10-19

### Fixed

- Edge container could not reach the broker: the compose file passed `MQTT_BROKER_URL`, which the binary never read; it now passes `CENTRAL_HOST` and `MQTT_PORT`.
- `SENSOR_ID` from the environment is honored (before, only `--sensor-id` worked, so every sensor was `bearing_01`).
- Serial access from the container: the non-root user could not open `/dev/tty*`. The compose file now adds the host's dialout group (`DIALOUT_GID`) and passes exactly one device (`SERIAL_PORT`); listing devices that do not exist makes Docker refuse to start.
- Removed a healthcheck that could never pass (the distroless image has no shell) and the unused `FFT_WINDOW_SIZE`.
- Run statistics counted only anomaly onset transitions; they now count every anomalous window.

### Changed

- **Breaking:** the edge `.env` uses `CENTRAL_HOST`, `MQTT_PORT`, `SERIAL_PORT` and `DIALOUT_GID`; the image tag is selectable with `AVENGE_EDGE_TAG`.

## [0.2.0] - 2026-06-18

### Added

- Scoring layer (`scoring.Combine`): the RMS detector's z-score and the band detector's maximum z-score are combined into one decision, so a strong band-specific signal cannot be outvoted by a calm overall RMS. The edge publishes `final_score` and `dominant_signal`, and the ClickHouse schema carries them.

### Fixed

- `edge/.env.example` values.

### Removed

- The compiled `edge-filter` binary is no longer tracked.

## [0.1.1] - 2026-06-17

### Changed

- `.env` is loaded from the current directory and from `edge/`, so the README commands work from the repository root. Configuration priority is verified by tests: `--broker` flag, then exported environment, then `.env`, then the default.

### Fixed

- Serial reader hung on noisy lines (resynchronization reworked); the RS-485 interface was chosen precisely for that scenario.
- Data race between closing the events channel and the workers in `Manager.Stop`, found by the race detector.
- `SENSOR_SAMPLE_RATE` from `.env` now reaches both the serial reader and the pipeline; before, both silently fell back to 1000 Hz, which would have shifted every computed frequency.

## [0.1.0] - 2026-06-16

First tagged release of the proof of concept (development since 2026-05-28).

### Added

- Edge engine in Go with no external dependencies: radix-2 Cooley-Tukey FFT, Swinging Door Trending compression, RMS and z-score anomaly detector, per-frequency-band detector, constant-memory streaming pipeline.
- MQTT 3.1.1 client on the standard library, a multi-sensor manager, a resilient client with reconnect and graceful shutdown through `context`.
- Sensor input: JSONL on stdin, and a serial reader for USB and RS-485.
- Configuration through `.env` files; a distroless ARM64-ready Dockerfile.
- Synthetic vibration signal generator (`firmware-sim`).
- Core stack in Docker Compose: Mosquitto, Telegraf, ClickHouse, Grafana, with a provisioned dashboard; severity travels from the detector to Grafana.
- CI build and test workflow and a tag-triggered release.

### Fixed

- End-to-end pipeline from MQTT to ClickHouse and Grafana stabilized; EMA bias, hysteresis and severity levels in the detector; telemetry flush and statistics sample rate; the ClickHouse password reaches the Grafana datasource.

[Unreleased]: https://github.com/casablanque-code/avenge/compare/v0.5.1...HEAD
[0.5.1]: https://github.com/casablanque-code/avenge/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/casablanque-code/avenge/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/casablanque-code/avenge/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/casablanque-code/avenge/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/casablanque-code/avenge/compare/v0.2.4...v0.3.0
[0.2.4]: https://github.com/casablanque-code/avenge/compare/v0.2.3...v0.2.4
[0.2.3]: https://github.com/casablanque-code/avenge/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/casablanque-code/avenge/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/casablanque-code/avenge/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/casablanque-code/avenge/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/casablanque-code/avenge/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/casablanque-code/avenge/releases/tag/v0.1.0
