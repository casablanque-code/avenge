# E-012: what makes the vibration profile cry wolf

**Question:** which setting of the vibration profile produces its false alarms (the length of the baseline average, the threshold, or the width of the frequency bands), and what does changing it cost in detection?
**Level:** S
**Status:** run 1 done. Variants, decision rule and predictions were committed before the harness existed (commit `59c8900`). The thresholds alone explain the false alarms, by giving up detection; no variant is a candidate. No setting of the present detector buys both.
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

- Source revision: branch `exp/e012-false-alarm-causes`, plan at `59c8900`, harness `TestExperimentFalseAlarmCauses` in `edge/internal/evaluate/experiment_test.go` committed together with this result. The model of the reference sensor's axis is now one function (`referenceAxis`) shared with E-011; E-011 was re-run after that change and gave identical numbers. Deterministic given the seeds.
- Machine: Intel Core i5-8365U @ 1.60 GHz, 6 CPUs visible, Ubuntu 24.04.4 LTS under WSL2, Go 1.27.0. About 50 s.
- Variants as listed above, applied to the resolved `vibration` profile at 1,600 Hz; nothing else overridden.

## Commands

```
cd edge
AVENGE_EXPERIMENT=false-alarm-causes go test -count=1 -timeout 30m -run TestExperimentFalseAlarmCauses -v ./internal/evaluate
```

## Run 1

2026-12-12. Raw output:

```text
E-012: vibration profile at 1600 Hz, window 320 ms; false alarms on 10 x 1 h of E-011's V1, detection on E-010's scenarios (seeds 1-3)

F0  as it is
  false alarms : 175 in 9.99 h = 17.52 per hour (95% upper 19.86); per seed [21 19 17 19 18 14 16 22 18 11]
  driven by    : band/shaft 57, band/fault 47, band/harmonic 40, band/hf_noise 31
  detection    : shaft step 3/3 (0.1 s) | tone step 3/3 (0.1 s) | shaft ramp 10 s 3/3 (1.0 s) | tone ramp 10 s 2/3 (3.3 s) | shaft ramp 1 min 0/3 | tone ramp 1 min 0/3 | shaft ramp 10 min 3/3 (143.8 s) | tone ramp 10 min 3/3 (88.1 s)
  steps ok yes, 10 s ramps 5/6, explains no, candidate no

F1a  time constant 10 s
  false alarms : 54 in 9.99 h = 5.40 per hour (95% upper 6.78); per seed [10 7 3 4 5 3 5 6 7 4]
  driven by    : band/shaft 22, band/fault 13, band/hf_noise 10, band/harmonic 9
  detection    : shaft step 3/3 (0.1 s) | tone step 3/3 (0.1 s) | shaft ramp 10 s 3/3 (1.0 s) | tone ramp 10 s 2/3 (3.3 s) | shaft ramp 1 min 0/3 | tone ramp 1 min 1/3 (21.2 s) | shaft ramp 10 min 2/3 (435.0 s) | tone ramp 10 min 1/3 (21.2 s)
  steps ok yes, 10 s ramps 5/6, explains no, candidate no

F1b  time constant 30 s
  false alarms : 21 in 9.99 h = 2.10 per hour (95% upper 3.03); per seed [4 2 0 1 4 0 2 5 2 1]
  driven by    : band/shaft 11, band/fault 4, band/harmonic 3, band/hf_noise 3
  detection    : shaft step 3/3 (0.1 s) | tone step 3/3 (0.1 s) | shaft ramp 10 s 3/3 (1.0 s) | tone ramp 10 s 3/3 (3.3 s) | shaft ramp 1 min 3/3 (3.3 s) | tone ramp 1 min 1/3 (21.2 s) | shaft ramp 10 min 0/3 | tone ramp 10 min 0/3
  steps ok yes, 10 s ramps 6/6, explains no, candidate no

F2  thresholds 5.0 / 5.5, clear 3.5
  false alarms : 4 in 9.99 h = 0.40 per hour (95% upper 0.92); per seed [1 1 0 0 0 0 0 1 1 0]
  driven by    : band/hf_noise 2, band/shaft 2
  detection    : shaft step 3/3 (0.1 s) | tone step 3/3 (0.1 s) | shaft ramp 10 s 1/3 (2.6 s) | tone ramp 10 s 1/3 (2.6 s) | shaft ramp 1 min 0/3 | tone ramp 1 min 0/3 | shaft ramp 10 min 0/3 | tone ramp 10 min 0/3
  steps ok yes, 10 s ramps 2/6, explains yes, candidate no

F3a  0-50 Hz band removed
  false alarms : 118 in 9.99 h = 11.81 per hour (95% upper 13.76); per seed [12 11 15 11 13 10 7 16 14 9]
  driven by    : band/fault 47, band/harmonic 40, band/hf_noise 31
  detection    : shaft step 3/3 (0.1 s) | tone step 3/3 (0.1 s) | shaft ramp 10 s 3/3 (1.0 s) | tone ramp 10 s 2/3 (3.3 s) | shaft ramp 1 min 0/3 | tone ramp 1 min 0/3 | shaft ramp 10 min 3/3 (143.8 s) | tone ramp 10 min 3/3 (88.1 s)
  steps ok yes, 10 s ramps 5/6, explains no, candidate no

F3b  two bands 0-400, 400-800 Hz
  false alarms : 75 in 9.99 h = 7.51 per hour (95% upper 9.10); per seed [9 8 6 9 5 8 8 10 10 2]
  driven by    : band/low 44, band/high 31
  detection    : shaft step 3/3 (0.1 s) | tone step 3/3 (0.4 s) | shaft ramp 10 s 3/3 (1.0 s) | tone ramp 10 s 0/3 | shaft ramp 1 min 0/3 | tone ramp 1 min 0/3 | shaft ramp 10 min 3/3 (143.8 s) | tone ramp 10 min 2/3 (226.6 s)
  steps ok yes, 10 s ramps 3/6, explains no, candidate no

F5  audio-like: 30 s, 5.0 / 5.5, 10 s learned
  false alarms : 0 in 9.97 h = 0.00 per hour (95% upper 0.30); per seed [0 0 0 0 0 0 0 0 0 0]
  driven by    : -
  detection    : shaft step 3/3 (0.1 s) | tone step 3/3 (0.1 s) | shaft ramp 10 s 3/3 (1.0 s) | tone ramp 10 s 1/3 (3.3 s) | shaft ramp 1 min 0/3 | tone ramp 1 min 0/3 | shaft ramp 10 min 0/3 | tone ramp 10 min 0/3
  steps ok yes, 10 s ramps 4/6, explains no, candidate no
```

*Detection* cells: scenario, seeds with an onset that the variant's own no-fault control does not have within one window, and in brackets the median latency from the start of the fault. *Steps ok*: all six steps detected within 2 s. *10 s ramps*: out of six (two kinds, three seeds).

### How far the detection cells can be trusted

The rule "an onset the control does not have" separates a detection from noise only while false alarms are rare against the length of the fault. A 10 min ramp plus its hold lasts 11 minutes; at F0's 17.5 per hour about three noise onsets fall into it, and once the fault has moved the baseline they no longer line up with the control's ([E-010](E-010-gradual-fault.md), "What went wrong"). So for **F0, F1a, F3a and F3b the 10 min cells are not evidence of detection**: E-010 showed F0 in anomaly in 0% of those windows. For F2 and F5, with few or no false alarms, the cells mean what they say. Steps and 10 s ramps are detected within seconds, before noise has a chance, and can be read for every variant.

## Observed vs expected

Decision rule as committed in `59c8900`:

| Variant | False alarms per hour | Explains (alone, at most 1.75) | Steps within 2 s | 10 s ramps | Candidate |
|---|---|---|---|---|---|
| F0, as it is | 17.52 | - | yes | 5/6 | no |
| F1a, time constant 10 s | 5.40 | no | yes | 5/6 | no |
| F1b, time constant 30 s | 2.10 | no (just) | yes | **6/6** | no |
| F2, thresholds 5.0 / 5.5 | **0.40** | **yes** | yes | 2/6 | no |
| F3a, 0-50 Hz band removed | 11.81 | no | yes | 5/6 | no |
| F3b, two wide bands | 7.51 | no | yes | 3/6 | no |
| F5, audio-like | **0** in 10 h | - | yes | 4/6 | **no** (10 s ramps below F0's 5) |

**The thresholds alone explain the false alarms, and they do it by giving up detection:** at 5.0 / 5.5 sigma the false alarms fall by a factor of 44, and the 10 s ramps found fall from 5 of 6 to 2 of 6. **No variant is a candidate.** The one that passes E-011's line (F5, none in ten hours) detects fewer 10 s ramps than the engine as it is and no ramp of a minute or longer.

Predictions:

- **P1** held: F0 is E-011 exactly (175 onsets, the same per seed).
- **P2** was wrong, narrowly: a 30 s time constant cut the false alarms by a factor of 8, to 2.10 per hour, just above the 1.75 line. It was also the only variant that **improved detection**: all six 10 s ramps, and all three 1 min shaft ramps (at 3.3 s, about 5% into the ramp), which F0 never found. A 10 s constant cut false alarms by a factor of 3 and changed detection little.
- **P3** was wrong: the thresholds alone did explain the false alarms. The cost is what P3 did not foresee.
- **P4** held for F3a: removing the noise-only band removed its 57 onsets and nothing else (175 to 118). It was wrong for F3b: two wide bands more than halved the false alarms (to 7.5 per hour), at the price of detection (the tone step took 0.4 s instead of 0.1 s, no 10 s tone ramp found).
- **P5** was wrong: F5 is not a candidate and found no 1 min ramp. Raising the thresholds cancelled what the longer time constant had gained.
- **P6** held: every variant detected every step within 0.4 s.

### What it suggests (not tested here)

One observation and one piece of arithmetic point at the structure of the detector rather than at its numbers:

- Every knob trades false alarms against detection; the longer time constant is the only one that moves both the right way, and not far enough.
- Under a steady ramp, a detector whose spread is an exponential average of squared deviations from its own lagging mean learns the lag as spread: with lag d and noise s the spread tends to the square root of d² + s², so the z-score settles **below 1** however long the ramp runs. If that is what happens, no threshold can catch a slow fault, and the spread must not learn from drift (a reference baseline kept from commissioning, or a spread estimated from short-term differences rather than from deviations from a lagging mean). This is arithmetic about the code, not a measurement: E-010's RMS probe read z of about 1 on the ramps, but under gravity it was blind to the steps as well (1.2 to 1.8), so it cannot tell.

Both belong to the ADR on the baseline and need their own test there.

**Tested since, in [E-013](E-013-spread-learns-drift.md):** the arithmetic holds for a one-minute shaft ramp and is wrong for slow faults. Over 10 minutes and an hour it is the mean, not the spread, that follows the fault, and the deviation left is a fraction of a sigma.

## What went wrong

Nothing in the run. In the plan, the 10 min detection cells were meant to be read for every variant; the run showed that for variants with frequent false alarms they cannot be (see above). The rule was not changed; the reading is stated next to it.

## What this does not show

- Which variant is right for a real sensor: the background is a model with white, stationary noise.
- Interactions beyond F5: one factor at a time, plus one combination.
- Anything about the audio profile.

## Next

1. ADR-0012 on the baseline: what to change in the structure of the detector (the spread learning from drift, a reference baseline kept from commissioning, an RMS without the DC part), with a test of the mechanism suggested above before the decision.
2. The change is judged by E-010 (run 2) and E-011 (run 2) as committed, and by this table: it has to beat F1b on false alarms and F0 on detection at the same time.
