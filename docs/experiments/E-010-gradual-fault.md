# E-010: a fault that grows slowly, on a sensor that feels gravity

**Question:** does the engine notice a fault that grows gradually instead of appearing at once, and does the RMS detector still see vibration when the axis also carries the 1 g of gravity that a real accelerometer delivers?
**Level:** S
**Status:** run 2 done, on the detector of [ADR-0012](../adr/0012-a-baseline-that-does-not-learn-the-fault.md): **H10 supported on this model**. Every step within 0.7 s, every ramp up to 10 minutes before it was complete, the hour-long ones as well, no false onset. Run 1 (the engine before): run 1 done. Pass line and predictions were committed before the harness existed (commit `1c86681`). H10 not supported; a false-alarm rate of 17 to 21 onsets per hour on a steady signal found on the way.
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

- Source revision: branch `exp/e010-gradual-fault`, plan at `1c86681`, harness `edge/internal/evaluate/experiment_test.go` committed together with this result. The result is deterministic given the seeds.
- Machine: Intel Core i5-8365U @ 1.60 GHz, 6 CPUs visible, Ubuntu 24.04.4 LTS under WSL2, Go 1.27.0.
- Profile: `vibration` at `SENSOR_SAMPLE_RATE=1600`, nothing overridden: 512-sample windows (0.32 s), 10 windows learned (3.2 s), baseline factor 0.1 per window (time constant 3.2 s), anomaly above 3.5 sigma (RMS) or 4.0 (bands), clears below 2.5.
- Signal: as described above, generated in the harness, seeds 1 to 3. Engine run offline through `evaluate.Run`, scored with `evaluate.Score`.
- Core stack: off.

## Commands

```
cd edge
AVENGE_EXPERIMENT=gradual-fault go test -count=1 -run TestExperimentGradualFault -v ./internal/evaluate
```

## Run 1

2026-12-12. Raw output:

```text
control: no fault, 3690 s
  seed 1: 21 onsets (20.5 per hour) at [49.6 s 51.2 s 122.6 s 207.4 s 409.6 s 900.2 s 973.1 s 1098.6 s 1145.3 s 1304.6 s 1491.2 s 1505.0 s 1679.4 s 1714.2 s 1734.7 s 2074.2 s 2664.3 s 2849.0 s 2979.8 s 3011.2 s 3170.2 s]
  seed 2: 20 onsets (19.5 per hour) at [3.5 s 5.1 s 239.0 s 759.7 s 1337.6 s 1379.5 s 1415.7 s 1615.7 s 1620.8 s 1968.0 s 2089.6 s 2388.8 s 2395.2 s 2558.7 s 2586.6 s 2965.4 s 3154.9 s 3309.8 s 3336.3 s 3647.7 s]
  seed 3: 17 onsets (16.6 per hour) at [32.6 s 39.4 s 713.6 s 1247.0 s 1441.6 s 1520.6 s 1794.2 s 2048.6 s 2155.2 s 2627.2 s 2966.4 s 3071.0 s 3366.4 s 3413.8 s 3498.2 s 3566.4 s 3573.8 s]

E-010: vibration profile at 1600 Hz, window 512, baseline 10 windows, alpha 0.10

scenario                 seed detected   latency  ramp done driven by        false  abn in A  RMS max z RMS in A not null first latency
shaft step                  1      yes     0.1 s          - band/shaft           0      100%       1.18      no        1        0.1 s
shaft step                  2      yes     0.1 s          - band/harmonic        2      100%       1.18      no        1        0.1 s
shaft step                  3      yes     0.1 s          - band/shaft           0      100%       1.76      no        1        0.1 s
shaft ramp 10 s             1      yes     1.0 s        10% band/harmonic        0       99%       1.04      no        1        1.0 s
shaft ramp 10 s             2      yes     0.4 s         4% band/harmonic        2      100%       0.76      no        1        0.4 s
shaft ramp 10 s             3      yes     1.0 s        10% band/harmonic        0       99%       1.02      no        1        1.0 s
shaft ramp 1 min            1      yes    19.6 s        33% band/shaft           0        1%       0.84      no        0            -
shaft ramp 1 min            2       no         -          - -                    2        0%       1.08      no        0            -
shaft ramp 1 min            3      yes     2.6 s         4% band/fault           0        1%       0.94      no        0            -
shaft ramp 10 min           1      yes    19.6 s         3% band/shaft           0        0%       0.90      no        4       87.8 s
shaft ramp 10 min           2      yes   209.0 s        35% band/shaft           2        0%       1.04      no        5      226.6 s
shaft ramp 10 min           3      yes     2.6 s         0% band/fault           0        0%       0.95      no        2      143.8 s
shaft ramp 1 h              1      yes    19.6 s         1% band/shaft           0        0%       1.04      no        8      230.2 s
shaft ramp 1 h              2      yes   209.0 s         6% band/shaft           2        0%       1.01      no        4      469.2 s
shaft ramp 1 h              3      yes     2.6 s         0% band/fault           0        0%       0.97      no        9      278.2 s
tone step                   1      yes     0.1 s          - band/fault           0      100%       0.79      no        1        0.1 s
tone step                   2      yes     0.1 s          - band/fault           2      100%       0.65      no        1        0.1 s
tone step                   3      yes     0.1 s          - band/fault           0      100%       1.01      no        1        0.1 s
tone ramp 10 s              1      yes    19.6 s       100% band/shaft           0        0%       0.79      no        0            -
tone ramp 10 s              2      yes     3.3 s        33% band/fault           2        0%       0.65      no        1        3.3 s
tone ramp 10 s              3      yes     2.6 s        26% band/fault           0       96%       1.01      no        1        3.3 s
tone ramp 1 min             1      yes    19.6 s        33% band/shaft           0        1%       0.84      no        0            -
tone ramp 1 min             2       no         -          - -                    2        0%       1.13      no        0            -
tone ramp 1 min             3      yes     2.6 s         4% band/fault           0        1%       0.97      no        0            -
tone ramp 10 min            1      yes    19.6 s         3% band/shaft           0        0%       0.89      no        2       87.8 s
tone ramp 10 min            2      yes   209.0 s        35% band/shaft           2        0%       1.02      no        5      226.6 s
tone ramp 10 min            3      yes     2.6 s         0% band/fault           0        0%       0.94      no        3       88.1 s
tone ramp 1 h               1      yes    19.6 s         1% band/shaft           0        0%       1.02      no        9      663.8 s
tone ramp 1 h               2      yes   209.0 s         6% band/shaft           2        0%       1.02      no       15      289.0 s
tone ramp 1 h               3      yes     2.6 s         0% band/fault           0        0%       0.98      no        5      143.8 s
shaft step, no gravity      1      yes     0.1 s          - band/shaft           0      100%      22.23     yes        1        0.1 s
shaft step, no gravity      2      yes     0.1 s          - band/harmonic        0      100%      22.24     yes        1        0.1 s
shaft step, no gravity      3      yes     0.1 s          - band/shaft           0      100%      22.31     yes        1        0.1 s
```

Columns: *detected* and *latency* are the evaluator's (the first onset inside the fault segment); *ramp done* is the share of the ramp completed at that moment; *false* counts onsets in the 30 s before the fault; *abn in A* is the share of fault windows in anomaly; *RMS max z* and *RMS in A* come from a second copy of the RMS detector fed the same windows; *not null* counts onsets in the fault that the control does not have within one window, and *first latency* is the first of them.

### What went wrong, and what was added after the first look

The first output had no control. It showed "detections" of the 1-minute, 10-minute and 1-hour ramps at exactly the same latencies (19.6 s, 209.0 s and 2.6 s for seeds 1, 2 and 3), whatever the ramp and whatever the kind of fault. A detection cannot be independent of the fault. So a control was added: the same seeds without any fault, 3,690 s long. Every sample draws the same noise in every scenario, so an onset that the control has at the same window is the noise. **The pass line was not changed**; the control only shows how to read it. Its limit: once a fault has moved the baseline, the noise onsets of the two runs drift apart, so later onsets that differ from the control are not automatically detections (see below).

## Observed vs expected

Judged against the pass line as committed in `1c86681`:

| Pass line | Result | Verdict |
|---|---|---|
| Steps, with gravity, onset within 2 s | All six (shaft, tone; three seeds) at 0.1 s, the first window | pass |
| 10 s ramps, onset before complete | Shaft: all three seeds, at 4 to 10% of the ramp. Tone: seeds 2 and 3 at 3.3 s, 33% of the ramp (for seed 3 the evaluator's first onset, at 2.6 s, is the control's); seed 1 only at 19.6 s, which the control has too | **fail** (tone, seed 1) |
| 1 min ramps, onset before complete | No onset that the control does not have, in any seed, either kind. Seed 2 has no onset at all | **fail** |
| 10 min ramps, onset before complete | The first onsets are the control's. Later ones differ from the control (first after 88 to 227 s), at a rate no higher than the control's false alarms, and the engine spends 0% of the fault windows in anomaly | **fail**: nothing that can be told from noise |
| 1 h ramps | As for 10 minutes. After the ramp the machine vibrates three times as hard, or carries a new 0.02 g tone, and the engine is in anomaly in 0% of the windows: the change is entirely absorbed | recorded |
| No false onset in the normal part | Seed 2: two onsets, at 3.5 s and 5.1 s, right after learning ends | **fail** |
| RMS detector under gravity | Shaft step with 1 g: RMS max z 1.18 to 1.76, never in anomaly. Without gravity: 22.2, in anomaly | **RMS blind under gravity** |

**H10 is not supported.** On this model the engine notices a fault that appears within a few seconds and does not notice one that takes a minute or longer: the baseline follows it.

Predictions:

- **P1** held. Steps were seen in the first window. With gravity they were carried by a band (`shaft`, `harmonic`, `fault`), never by `rms`; without gravity a band still came first, and the RMS detector entered anomaly too.
- **P2** and **P3** held: no ramp of a minute or longer was detected distinguishably from noise, of either kind.
- **P4** was wrong in an instructive way: 10 s shaft ramps were caught early (4 to 10% of the ramp), not near their end; tone ramps at a third of the ramp, or not at all. A threefold rise within 10 s is fast against a 3.2 s time constant only at its start.
- **P5** was wrong. Seed 2 raised two onsets 0.3 s and 1.9 s after learning ended.

### The finding that was not asked for: twenty alarms an hour

The control is a steady machine with nothing wrong, and the engine raises 21, 20 and 17 onsets in an hour (seeds 1, 2, 3): one false alarm every three minutes or so. The pass line of this experiment did not ask about it, so it is recorded here and not judged. It is the more serious result. A z-score threshold of 3.5 or 4 sigma suggests a false alarm per many hours; five detectors (RMS and four bands) compared every 0.32 s against a baseline whose spread is itself estimated from a 3.2 s average make that suggestion wrong. The vibration defaults were only ever exercised on the simulator, whose shaft vibration is about thirty times larger than this model's.

## What went wrong

- The first output was read with the wrong assumption: that an onset inside the fault segment is a detection. With a false-alarm rate of twenty an hour, a long segment always contains onsets. Per-segment truth needs a control whenever the segment is long against the time between false alarms; the evaluator's rules say how an onset is attributed, not whether it is caused. Recorded in [LAB-NOTES](../LAB-NOTES.md).

## What this does not show

- Anything about a real machine, a real sensor or a real mounting: it is a model, and a crude one (no resonances, no load changes, no temperature drift).
- How slowly a fault may grow before the engine misses it in general; only these five ramp times.
- Anything about the audio profile, whose baseline time constant is 30 s, not 3.2 s.
- Whether the false-alarm rate on a real sensor is higher or lower: the model's noise is white and stationary, a real machine's is neither.

## Run 2

2026-12-12, after ADR-0012 made candidate K5 the default of both profiles (branch `feat/adr-0012-baseline`). Same harness, seeds and pass line; nothing in the harness changed, the profile did. Raw output:

```text
control: no fault, 3690 s
  seed 1: 0 onsets (0.0 per hour) at []
  seed 2: 0 onsets (0.0 per hour) at []
  seed 3: 0 onsets (0.0 per hour) at []

E-010: vibration profile at 1600 Hz, window 512, baseline 10 windows, alpha 0.01

scenario                 seed detected   latency  ramp done driven by        false  abn in A  RMS max z RMS in A not null first latency
shaft step                  1      yes     0.7 s          - band/harmonic        0       99%       1.56      no        1        0.7 s
shaft step                  2      yes     0.7 s          - band/harmonic        0       99%       1.40      no        1        0.7 s
shaft step                  3      yes     0.7 s          - band/harmonic        0       99%       1.86      no        1        0.7 s
shaft ramp 10 s             1      yes     1.7 s        17% band/harmonic        0       98%       1.43      no        1        1.7 s
shaft ramp 10 s             2      yes     1.4 s        14% band/harmonic        0       98%       1.25      no        1        1.4 s
shaft ramp 10 s             3      yes     1.7 s        17% band/harmonic        0       98%       1.34      no        1        1.7 s
shaft ramp 1 min            1      yes     3.9 s         7% band/harmonic        0       97%       1.20      no        1        3.9 s
shaft ramp 1 min            2      yes     4.2 s         7% band/harmonic        0       97%       1.17      no        1        4.2 s
shaft ramp 1 min            3      yes     4.2 s         7% band/harmonic        0       97%       1.17      no        1        4.2 s
shaft ramp 10 min           1      yes   183.4 s        31% drift/harmonic       0       72%       0.92      no        1      183.4 s
shaft ramp 10 min           2      yes   184.1 s        31% drift/harmonic       0       72%       1.09      no        1      184.1 s
shaft ramp 10 min           3      yes   183.4 s        31% drift/harmonic       0       72%       0.86      no        1      183.4 s
shaft ramp 1 h              1      yes   954.0 s        26% drift/harmonic       0       74%       1.01      no        1      954.0 s
shaft ramp 1 h              2      yes   962.0 s        27% drift/harmonic       0       74%       1.05      no        1      962.0 s
shaft ramp 1 h              3      yes   949.5 s        26% drift/harmonic       0       74%       0.93      no        1      949.5 s
tone step                   1      yes     0.7 s          - band/fault           0       99%       0.81      no        1        0.7 s
tone step                   2      yes     0.7 s          - band/fault           0       99%       0.66      no        1        0.7 s
tone step                   3      yes     0.7 s          - band/fault           0       99%       0.93      no        1        0.7 s
tone ramp 10 s              1      yes     5.5 s        55% band/fault           0       92%       0.81      no        1        5.5 s
tone ramp 10 s              2      yes     4.6 s        46% band/fault           0       94%       0.67      no        1        4.6 s
tone ramp 10 s              3      yes     5.8 s        58% band/fault           0       92%       0.92      no        1        5.8 s
tone ramp 1 min             1      yes    58.0 s        97% drift/fault          0       52%       0.83      no        1       58.0 s
tone ramp 1 min             2      yes    56.7 s        95% drift/fault          0       53%       1.14      no        1       56.7 s
tone ramp 1 min             3      yes    56.1 s        93% drift/fault          0       53%       0.87      no        1       56.1 s
tone ramp 10 min            1      yes   391.8 s        65% drift/fault          0       41%       0.83      no        1      391.8 s
tone ramp 10 min            2      yes   378.0 s        63% drift/fault          0       43%       1.04      no        1      378.0 s
tone ramp 10 min            3      yes   372.2 s        62% drift/fault          0       44%       0.86      no        1      372.2 s
tone ramp 1 h               1      yes  2190.5 s        61% drift/fault          0       40%       1.00      no        1     2190.5 s
tone ramp 1 h               2      yes  2127.1 s        59% drift/fault          0       42%       1.05      no        1     2127.1 s
tone ramp 1 h               3      yes  2083.0 s        58% drift/fault          0       43%       0.95      no        1     2083.0 s
shaft step, no gravity      1      yes     0.7 s          - band/harmonic        0       99%      22.21     yes        1        0.7 s
shaft step, no gravity      2      yes     0.7 s          - band/harmonic        0       99%      22.19     yes        1        0.7 s
shaft step, no gravity      3      yes     0.7 s          - band/harmonic        0       99%      22.35     yes        1        0.7 s
```

| Scenario | Pass line | Run 2 |
|---|---|---|
| Steps, shaft and tone | onset within 2 s | **pass**: 0.7 s in all six |
| Ramps of 10 s | before complete | **pass**: 1.4 to 5.8 s |
| Ramps of 1 min | before complete | **pass**: shaft at 4 s; tone by drift at 56 to 58 s (thin) |
| Ramps of 10 min | before complete | **pass**, by drift: shaft at 183 s, tone at 372 to 392 s |
| 1 h ramps (recorded) | - | found by drift at 950 to 2,190 s |
| Normal part | no false onset | **pass**: none; the control has none in 3,690 s |
| RMS under gravity | recorded | still blind (max z 0.7 to 1.9) |

**H10 is supported on this model.** Unlike run 1, the detections can be read as such: the control is silent, so "not in the control" is no longer a coin toss.

## Next

1. The baseline is what has to change, not the thresholds: a reference learned at commissioning and kept, next to the fast baseline, and an RMS without the DC part. That is a decision for an ADR, judged by this experiment and by a false-alarm pass line on the control, written before the change.
2. A pass line for the false-alarm rate on a steady signal, in its own experiment or as a run 2 of this one, before any detector change.
3. Run 2 of this experiment on the changed detector, same seeds, same harness, same pass line. **Done** (above).
4. Real recordings: E-009 and E-006. The 1.5 ratio and the 20 s reference have not met a machine whose level wanders with load and temperature.
