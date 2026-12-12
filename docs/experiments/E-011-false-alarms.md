# E-011: how often does the engine cry wolf on a machine with nothing wrong

**Question:** on a steady signal with nothing wrong, how many onsets per hour does the engine raise, what drives them, and how long do they last?
**Level:** S
**Status:** planned. Pass line and predictions written before the harness exists.
**Hypotheses:** H11 (new)

## Why this one

[E-010](E-010-gradual-fault.md) found, without asking, 17 to 21 onsets per hour on a model of the reference sensor with no fault at all. Every earlier check of false alarms was short: 37 minutes of synthetic sound in [E-002](E-002-tone-sweep.md), 10 minutes in CI tests. The detector is about to change ([E-010](E-010-gradual-fault.md#next)), and a change that catches slow faults by raising more alarms would be no improvement. This experiment fixes the false-alarm pass line **before** that change, measures the engine as it is, and is then run again on every change.

## The signals (models, not recordings)

Ten seeds, one hour each: ten hours per background. Every background is steady by construction: nothing in it changes but the noise.

| ID | Background | Profile | Model |
|---|---|---|---|
| V1 | Vibration on the reference sensor | `vibration` at 1,600 Hz | The control of E-010: 1 g of gravity on the axis, 50 Hz shaft at 0.03 g with harmonics at 100 Hz (0.010 g) and 150 Hz (0.004 g), white noise 0.012 g RMS, quantised to 3.9 mg |
| V2 | The same without gravity | `vibration` at 1,600 Hz | V1 with the 1 g removed, so the RMS detector can see the vibration (as on the simulator) |
| A1 | Quiet room | `audio` at 16,000 Hz | 120 Hz hum 0.020, white noise 0.004, quantised to 16 bits (the background of the band-only test in CI) |
| A2 | Steady ambient | `audio` at 16,000 Hz | 120 Hz hum 0.030 and 360 Hz 0.010, white noise 0.010 with a 15% swell at 0.3 Hz, quantised to 16 bits (the background of `TestAudioProfileStaysQuietOnSteadyAmbientSound`) |

Each hour is one `normal` segment, scored by the evaluator ([ADR-0011](../adr/0011-score-the-detector-offline-against-labelled-segments.md)): every onset is a false alarm. Reported per background: onsets per seed, the total, the rate per hour, an upper 95% bound for the rate (Poisson), what drove each onset (`rms`, or which band), and how long the engine stayed in anomaly each time.

## Pass line (written before the first run)

A machine that raises an alarm more than about once a shift will not be believed for long. Ten hours cannot show a rate of once a day, so the line is set at what ten hours can show:

| Background | Pass line |
|---|---|
| V1, A1, A2 (what the tool is for: a steady machine, a steady room) | At most 1 onset in the 10 hours |
| V2 | Recorded, not judged (no real accelerometer axis is free of gravity unless it is horizontal; this is the simulator's case) |

**H11** ("on a steady signal the engine raises at most one false alarm in ten hours") is supported only if all three judged backgrounds pass.

The same pass line, same seeds and same harness judge every change to the detector. A change that improves [E-010](E-010-gradual-fault.md) and fails this line is not an improvement.

## Predictions (made before the run)

- **P1.** V1 fails, at 15 to 25 onsets per hour (E-010's control gave 17 to 21).
- **P2.** In V1 the onsets are driven by bands, not by `rms`: under gravity the RMS detector barely moves.
- **P3.** V2 raises more onsets than V1: the RMS detector adds its own.
- **P4.** A1 and A2 do better than V1 (a 30 s baseline time constant instead of 3.2 s, thresholds of 5.0 and 5.5 sigma instead of 3.5 and 4.0). Whether they pass the line, we do not predict.
- **P5.** False episodes are short: most last one or two windows.

## Setup

Filled in at the run.

## Commands

```
cd edge
AVENGE_EXPERIMENT=false-alarms go test -count=1 -timeout 30m -run TestExperimentFalseAlarms -v ./internal/evaluate
```

## Run 1

Not yet.

## What this will not show

- The false-alarm rate on a real sensor or a real room. Real noise is neither white nor stationary; these models are the easy case, so a failure here is a failure, and a pass is only a first step.
- Anything about non-steady backgrounds (speech, television): that is [E-007](E-007-living-room-model.md).
- A rate of once a day or lower: ten hours cannot show it.
