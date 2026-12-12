# E-010: a fault that grows slowly, on a sensor that feels gravity

**Question:** does the engine notice a fault that grows gradually instead of appearing at once, and does the RMS detector still see vibration when the axis also carries the 1 g of gravity that a real accelerometer delivers?
**Level:** S
**Status:** planned. Pass line and predictions written before the harness exists.
**Hypotheses:** H10 (new), H2

## Why this one

Machines rarely fail in a step. A bearing or an imbalance grows over hours to weeks. Every detection measured so far (E-002, E-007) was a step or a one-second fade-in. Two things in the code suggest the engine may not see anything slower:

- **The baseline follows the signal.** Outside an anomaly both detectors update their baseline every window with an exponential average, factor 0.1 for the vibration profile. At 1,600 Hz and 512-sample windows that is a time constant of about 3.2 s: a change that takes much longer than that could be absorbed into "normal" before it ever stands out.
- **The RMS detector sees the DC part of the signal.** The band detector removes the mean of each window, the RMS detector does not. On a real Z axis the mean is about 1 g, so a vibration of a few tens of mg changes the window RMS by a tiny fraction of a percent. The simulator in `firmware-sim/` hides this: it puts 1 g of shaft vibration on 1 g of gravity (and a fault of up to 1.8 g, which would clip the ±2 g range of the reference sensor).

A throwaway probe during a review (December 2026, not committed, so not a result) suggested both. This experiment replaces it with a committed harness and a pass line.

## The signal (a model of the reference sensor, not a recording)

- 1,600 Hz, the rate of the reference firmware (`firmware/ADXL345/adxl345.ino`), vibration profile as it is: 512-sample windows, the first 10 windows (3.2 s) learned as normal, anomaly above 3.5 sigma (RMS) or 4.0 sigma (a band), built-in bands shaft 0-50, harmonic 50-150, fault 150-400, hf_noise 400-800 Hz.
- Z axis: 1 g of gravity, a 50 Hz shaft at 0.03 g with harmonics at 100 Hz (0.010 g) and 150 Hz (0.004 g), white sensor noise of 0.012 g RMS (roughly the ADXL345's noise over an 800 Hz band), quantised to the sensor's 3.9 mg step.
- Normal for the first 30 s. The fault begins at 30 s, grows linearly over the ramp time, then holds at its final level for 60 s.
- Two kinds of fault:
  - **shaft:** the 50 Hz component and its harmonics grow to 3 times their amplitude (an imbalance getting worse: broadband RMS rises);
  - **tone:** a 230 Hz component in the fault band grows from 0 to 0.02 g (a defect frequency appearing: the RMS barely moves).
- Ramp times: 0 (a step), 10 s, 1 min, 10 min, 1 h. One control: the shaft step with **no** gravity (DC 0), as the simulator effectively does.
- Seeds 1 to 3.

## Scoring

With the evaluator's rules ([experiments README](README.md#scoring-a-run-against-known-truth), [ADR-0011](../adr/0011-score-the-detector-offline-against-labelled-segments.md)): the first 30 s are one `normal` segment, the rest one `abnormal` segment. Reported per scenario and seed: whether an onset falls in the abnormal segment, its latency, the share of the ramp completed at that moment, what drove it (`rms` or `band`, and which band), false onsets in the normal part, and the share of abnormal windows in anomaly.

## Pass line (written before the first run)

H10 is **supported on this model** only if all of these hold in all three seeds:

| Scenario | Pass line |
|---|---|
| Steps (shaft, tone, with gravity) | Onset within 2 s of the start of the fault |
| Ramps of 10 s, 1 min and 10 min, both kinds | Onset before the ramp is complete |
| 1 h ramps | Recorded, not judged |
| Normal part, every scenario | No false onset |

And, separately, for the RMS detector: in the shaft step **with** gravity, the onset must be driven by `rms` or the RMS detector's z-score must at least cross its threshold. Recorded as **RMS blind under gravity** if it does not.

## Predictions (made before the run, after the throwaway probe, so not blind)

- **P1.** All steps are detected within 2 s. With gravity, the shaft step is carried by a band (`harmonic` or `shaft`), not by `rms`; without gravity, by `rms` or a band.
- **P2.** Shaft ramps of 1 min and longer are not detected at all: the baseline keeps up.
- **P3.** Tone ramps of 1 min and longer are not detected either; the band baseline follows just as fast.
- **P4.** 10 s ramps: undecided. They may be caught before they complete, near their end.
- **P5.** No false onsets in the first 30 s.

If P2 and P3 hold, H10 is **not supported**, and the detector's baseline (not its thresholds) is what has to change. That decision goes into an ADR, and this experiment is the measurement it will be judged by.

## Setup

Filled in at the run.

## Commands

```
cd edge
AVENGE_EXPERIMENT=gradual-fault go test -count=1 -run TestExperimentGradualFault -v ./internal/evaluate
```

## Run 1

Not yet.

## What this will not show

- Anything about a real machine, a real sensor or a real mounting: it is a model, and a crude one (no resonances, no load changes, no temperature drift).
- How slowly a fault may grow before the engine misses it in general; only these five ramp times.
- Anything about the audio profile, whose baseline time constant is 30 s, not 3.2 s.
