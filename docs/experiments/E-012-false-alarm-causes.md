# E-012: what makes the vibration profile cry wolf

**Question:** which setting of the vibration profile produces its false alarms (the length of the baseline average, the threshold, or the width of the frequency bands), and what does changing it cost in detection?
**Level:** S
**Status:** planned. Variants, decision rule and predictions written before the harness exists.
**Hypotheses:** H11 (diagnosis), H10 (side effect)

## Why this one

[E-011](E-011-false-alarms.md) measured 17.5 false onsets per hour for the vibration profile on a steady model of the reference sensor, all from the frequency bands, most from a band that holds only noise, while the audio profile raised none in 20 hours. It offered an explanation it did not test: a noisy band energy compared with a spread estimated from a short average. Before an ADR changes the baseline, the cause is measured. Changing several things at once and keeping what passes would be tuning, not knowing.

## Variants

All on the vibration profile at 1,600 Hz (512-sample windows, 0.32 s). Each changes one thing against **F0**, the profile as it is, except F5, which combines.

| ID | What changes | Values |
|---|---|---|
| F0 | nothing (control; must reproduce E-011's 17.5 per hour) | baseline time constant 3.2 s, RMS 3.5 / bands 4.0 sigma, bands 0-50, 50-150, 150-400, 400-800 Hz |
| F1a | baseline time constant | 10 s |
| F1b | baseline time constant | 30 s (the audio profile's) |
| F2 | thresholds | RMS 5.0 / bands 5.5 sigma, clear below 3.5 (the audio profile's) |
| F3a | bands | the noise-only 0-50 Hz band removed; the other three as they are |
| F3b | bands | two wide bands, 0-400 and 400-800 Hz |
| F5 | audio-like (combination) | time constant 30 s, thresholds as F2, 10 s learned at the start |

## Measurements

For each variant:

1. **False alarms:** E-011's background V1 (the reference-sensor model under 1 g), ten seeds of one hour, onsets per hour.
2. **Detection:** E-010's scenarios with gravity, seeds 1 to 3: the shaft and tone steps, the 10 s, 1 min and 10 min ramps. A detection is an onset in the fault that the variant's own no-fault control does not have within one window (E-010's rule), and its latency.

## Decision rule (written before the first run)

- A setting **explains** the false alarms if changing it alone (F1a to F3b) brings V1 to at most 1.75 per hour, a tenth of F0.
- A variant is a **candidate** for the detector change only if it passes E-011's line on V1 (at most 1 onset in 10 hours), still detects every step within 2 s in all seeds, and detects at least as many 10 s ramps as F0.
- Nothing here changes the engine's defaults. A candidate goes into an ADR, and the change is then judged by E-010 and E-011 as committed.

## Predictions (before the run)

- **P1.** F0 reproduces E-011: 17.5 per hour (the same seeds and model).
- **P2.** F1b (30 s) alone explains the false alarms: at most 1.75 per hour. F1a (10 s) cuts them, by less.
- **P3.** F2 (thresholds) cuts them a lot but does not explain them alone: above 1.75 per hour.
- **P4.** F3a removes roughly the share of the 0-50 Hz band (about a third) and no more; F3b changes little. Band width is not the main cause.
- **P5.** F5 is a candidate, and as a side effect detects the 1 min ramps that F0 missed; not the 10 min ones.
- **P6.** Every variant still detects the steps.

## Setup

Filled in at the run.

## Commands

```
cd edge
AVENGE_EXPERIMENT=false-alarm-causes go test -count=1 -timeout 30m -run TestExperimentFalseAlarmCauses -v ./internal/evaluate
```

## Run 1

Not yet.

## What this will not show

- Which variant is right for a real sensor: the background is a model with white, stationary noise.
- Interactions beyond F5: one factor at a time, plus one combination.
- Anything about the audio profile.
