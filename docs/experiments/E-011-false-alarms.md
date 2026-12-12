# E-011: how often does the engine cry wolf on a machine with nothing wrong

**Question:** on a steady signal with nothing wrong, how many onsets per hour does the engine raise, what drives them, and how long do they last?
**Level:** S
**Status:** run 2 done, on the detector of [ADR-0012](../adr/0012-a-baseline-that-does-not-learn-the-fault.md): **H11 supported on these models**, no false onset in 10 hours on any background. Run 1 (the engine before; pass line and predictions committed at `877a7da`): H11 not supported: the vibration profile raises about 18 false onsets per hour; the audio profile raised none in 20 hours.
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

- Source revision: branch `exp/e011-false-alarms`, plan at `877a7da`, harness `TestExperimentFalseAlarms` in `edge/internal/evaluate/experiment_test.go` committed together with this result. Deterministic given the seeds.
- Machine: Intel Core i5-8365U @ 1.60 GHz, 6 CPUs visible, Ubuntu 24.04.4 LTS under WSL2, Go 1.27.0. The run takes about 70 s (seeds in parallel).
- Profiles as they are, nothing overridden. `vibration` at 1,600 Hz: 512-sample windows (0.32 s), 10 windows learned, baseline factor 0.1 per window (3.2 s), RMS above 3.5 sigma, bands above 4.0, built-in bands shaft 0-50, harmonic 50-150, fault 150-400, hf_noise 400-800 Hz. `audio` at 16,000 Hz: 1,024-sample windows (64 ms), 10 s learned, baseline time constant 30 s, RMS above 5.0 sigma, bands above 5.5, bands low 0-250, mid 250-2000, high 2000-8000 Hz.
- Core stack: off.

## Commands

```
cd edge
AVENGE_EXPERIMENT=false-alarms go test -count=1 -timeout 30m -run TestExperimentFalseAlarms -v ./internal/evaluate
```

## Run 1

2026-12-12. Raw output:

```text
E-011: 10 seeds of 3600 s per background

V1 vibration, 1 g (profile vibration, 1600 Hz, window 320 ms)
  onsets per seed : [21 19 17 19 18 14 16 22 18 11]
  total           : 175 in 9.99 h scored = 17.52 per hour (95% upper bound 19.86 per hour)
  driven by       : band/shaft 57, band/fault 47, band/harmonic 40, band/hf_noise 31
  episode length  : median 1 windows (0.32 s), max 2 windows (0.64 s)

V2 vibration, no gravity (profile vibration, 1600 Hz, window 320 ms)
  onsets per seed : [26 24 17 21 17 18 16 15 16 12]
  total           : 182 in 9.99 h scored = 18.22 per hour (95% upper bound 20.60 per hour)
  driven by       : band/shaft 56, band/harmonic 47, band/fault 43, band/hf_noise 36
  episode length  : median 1 windows (0.32 s), max 2 windows (0.64 s)

A1 quiet room (profile audio, 16000 Hz, window 64 ms)
  onsets per seed : [0 0 0 0 0 0 0 0 0 0]
  total           : 0 in 9.97 h scored = 0.00 per hour (95% upper bound 0.30 per hour)
  driven by       : -

A2 steady ambient (profile audio, 16000 Hz, window 64 ms)
  onsets per seed : [0 0 0 0 0 0 0 0 0 0]
  total           : 0 in 9.97 h scored = 0.00 per hour (95% upper bound 0.30 per hour)
  driven by       : -
```

"Scored" excludes the learning period at the start of each hour. The upper bound is the one-sided 95% Poisson bound on the count, divided by the scored hours.

## Observed vs expected

| Background | Result | Pass line | Verdict |
|---|---|---|---|
| V1, vibration under 1 g | 175 onsets in 10 h, 17.5 per hour (11 to 22 per seed) | at most 1 | **fail** |
| A1, quiet room | 0 in 10 h (upper bound 0.30 per hour) | at most 1 | pass |
| A2, steady ambient | 0 in 10 h (upper bound 0.30 per hour) | at most 1 | pass |
| V2, vibration without gravity | 182 onsets, 18.2 per hour | recorded | - |

**H11 is not supported**: it holds for the audio profile on these two backgrounds and fails for the vibration profile by a factor of about 175.

Predictions:

- **P1** held: 17.5 per hour, inside 15 to 25.
- **P2** held: all 175 onsets in V1 were driven by a band, none by `rms`.
- **P3** was wrong. Without gravity the RMS detector could see the vibration, and still drove no onset at all; V2 is V1 within the spread of the seeds (182 against 175). The RMS detector is not where the false alarms come from, with or without gravity.
- **P4** held, more clearly than expected: none at all in 20 hours of sound.
- **P5** held: every false episode lasted one or two windows (0.32 to 0.64 s).

### Where they come from

The onsets are spread over all four bands, and the most come from `shaft` (0 to 50 Hz: 57 in V1, 56 in V2), a band in which the model has **no signal at all**: the shaft runs at 50 Hz, which falls into the next band. At 1,600 Hz and 512-point windows that band is 16 bins of white noise. The fewest come from `hf_noise` (400 to 800 Hz, 128 bins: 31 and 36).

That pattern is consistent with an explanation we have **not tested**: the band energy of a window is a noisy quantity, the noisier the fewer bins it averages, and the vibration profile compares it with a mean and a spread estimated from a short exponential average (a time constant of 10 windows, 3.2 s, at a factor of 0.1). An estimated spread that happens to be small makes a 4 sigma excursion common. The audio profile's time constant is about 470 windows (30 s of 64 ms) and asks for 5.5 sigma, and raised nothing. Which of the two (the length of the average, the threshold, or the width of the band) does the work is for the next experiment, not for this paragraph.

## What went wrong

The harness's own check of the Poisson bound failed the first time: the expected value written into the test for five events (9.154) was wrong, the code (10.513) was right. Found before the run, by the check written for it.

## What this does not show


- The false-alarm rate on a real sensor or a real room. Real noise is neither white nor stationary; these models are the easy case, so a failure here is a failure, and a pass is only a first step.
- Anything about non-steady backgrounds (speech, television): that is [E-007](E-007-living-room-model.md).
- A rate of once a day or lower: ten hours cannot show it.

## Run 2

2026-12-12, after ADR-0012 made candidate K5 the default of both profiles. Same harness, seeds and pass line. Raw output:

```text
E-011: 10 seeds of 3600 s per background

V1 vibration, 1 g (profile vibration, 1600 Hz, window 320 ms)
  onsets per seed : [0 0 0 0 0 0 0 0 0 0]
  total           : 0 in 9.99 h scored = 0.00 per hour (95% upper bound 0.30 per hour)
  driven by       : -

V2 vibration, no gravity (profile vibration, 1600 Hz, window 320 ms)
  onsets per seed : [0 0 0 0 0 0 0 0 0 0]
  total           : 0 in 9.99 h scored = 0.00 per hour (95% upper bound 0.30 per hour)
  driven by       : -

A1 quiet room (profile audio, 16000 Hz, window 64 ms)
  onsets per seed : [0 0 0 0 0 0 0 0 0 0]
  total           : 0 in 9.97 h scored = 0.00 per hour (95% upper bound 0.30 per hour)
  driven by       : -

A2 steady ambient (profile audio, 16000 Hz, window 64 ms)
  onsets per seed : [0 0 0 0 0 0 0 0 0 0]
  total           : 0 in 9.97 h scored = 0.00 per hour (95% upper bound 0.30 per hour)
  driven by       : -
```

| Background | Run 1 | Run 2 | Pass line | Verdict |
|---|---|---|---|---|
| V1 | 175 | **0** (upper bound 0.30 per hour) | at most 1 | **pass** |
| A1 | 0 | 0 | at most 1 | pass |
| A2 | 0 | 0 | at most 1 | pass |
| V2 | 182 | 0 | recorded | - |

**H11 is supported on these models.** What did it, per [E-012](E-012-false-alarm-causes.md) and [E-014](E-014-detector-candidates.md): a 30 s time constant cut them eightfold, and asking for three windows in a row removed the rest, which lasted one or two.

## Next

1. The cause of the vibration profile's false alarms is measured, not guessed: the same harness with the baseline average lengthened, the threshold raised, and the narrow bands widened, one at a time. That measurement feeds the ADR on the baseline ([E-010](E-010-gradual-fault.md#next)).
2. Every change to the detector is judged by this pass line (run 2, 3, ...) together with E-010. Run 2 done (above).
3. Real recordings (E-009, E-004, E-006): models are the easy case.
