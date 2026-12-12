# E-014: candidates for a baseline that does not learn the fault

**Question:** which of the detector designs proposed in ADR-0012 passes the false-alarm line of E-011 and the detection line of E-010 at the same time, without making the audio profile worse?
**Level:** S
**Status:** run 2 done: **K5 qualifies** and is the default of both profiles ([ADR-0012](../adr/0012-a-baseline-that-does-not-learn-the-fault.md) accepted). Run 1: The candidates and the rule are in [ADR-0012](../adr/0012-a-baseline-that-does-not-learn-the-fault.md), committed before any of them was implemented (commit `c0b0019`). **No candidate qualifies.** K3 passes every vibration line (no false alarm in 10 hours, every ramp up to an hour), and fails on the audio profile: the spread from window-to-window differences turns a slowly wandering noise level into 10,725 false onsets in 10 hours. The engine is unchanged.
**Hypotheses:** H10, H11

## Candidates

Built cumulatively, all on the profiles as they are otherwise:

| ID | Components (ADR-0012, option 3) |
|---|---|
| K0 | the engine as it is |
| K1 | A: fast detector with a 30 s time constant and a spread from window-to-window differences |
| K2 | A + B: an onset needs 3 consecutive windows above the threshold |
| K3 | A + B + C: a reference per channel, learned over the first 20 s and kept; drift at 1.5 times the reference (smoothed over 30 s), clear below 1.25 |
| K4 | A + B + C + D: RMS without the DC part |

## Measurements

For each candidate:

1. **False alarms, vibration:** E-011's V1, ten seeds of one hour.
2. **Detection, vibration:** E-010's scenarios with gravity (steps, ramps of 10 s, 1 min, 10 min, 1 h; shaft and tone; seeds 1 to 3), detection against the candidate's own no-fault control, plus false onsets in the first 30 s.
3. **Audio:** E-011's A1 and A2 (ten seeds of one hour each), and E-002's quiet room with a 3 kHz tone of amplitude 0.004 switched on at 45 s, seeds 1 to 5, latency of the first onset.

## Pass line

The rule of ADR-0012, copied here so that this file is complete: a candidate qualifies if V1 has at most 1 false onset in 10 hours; every step is detected within 2 s; every 10 s, 1 min and 10 min ramp of both kinds in all three seeds is detected before it is complete; no onset falls in the first 30 s; A1 and A2 have at most 1 false onset in 10 hours each; and the quiet-room tone is detected within 1 s in all five seeds. The 1 h ramps are recorded, not judged. Of several qualifying candidates, the one with the fewest components wins.

## Predictions

- **P1.** K1 alone cuts the false alarms to about E-012's F1b (2 per hour) and catches the one-minute shaft ramps; it does not qualify.
- **P2.** K2 brings V1 under the line: false episodes are one or two windows long.
- **P3.** Neither K1 nor K2 catches the 10 min ramps; K3 does, through drift, and the 1 h ramps as well.
- **P4.** K3 fails nothing on audio. Whether K3 qualifies depends on the tone ramp: 0 to 0.02 g in the fault band is about 2.3 times its noise level, above the 1.5 ratio, so it should.
- **P5.** K4 changes nothing on these lines (the RMS detector drives no onset in them) and is kept or dropped on the rule's "fewest components": it would only be chosen for a reason this experiment does not measure, so it will not be chosen here.

## Setup

- Implementation: the components are options of `anomaly.Config`, `anomaly.BandConfig` and `sensor.SensorConfig` (`SpreadFromDiffs`, `Persist`, `Reference`, `RMSWithoutDC`), off by default; with all of them off the engine is unchanged (K0 reproduces E-011 and E-012's F0 exactly). A drift onset carries the signal `drift` and names the band with the highest ratio.
- One detail decided while implementing, found by a unit test before any run: with persistence, a window above the threshold that is still being counted does **not** update the baseline. Without that, the baseline learned a step during the very windows meant to confirm it, and a 3-window step was never entered.
- Harness `TestExperimentDetectorCandidates` and `e014Candidate` in `edge/internal/evaluate/experiment_test.go`; time constants converted with each profile's window (vibration 0.32 s, audio 0.064 s).
- Detection: each scenario against a no-fault control of the same length and seed; a ramp counts if its first genuine onset comes no later than the ramp's length after the start, a step within 2 s; "early" counts onsets that end before the fault starts.
- Machine: as [E-012](E-012-false-alarm-causes.md). About 6 minutes. Deterministic given the seeds.

## Commands

```
cd edge
AVENGE_EXPERIMENT=detector-candidates go test -count=1 -timeout 60m -run TestExperimentDetectorCandidates -v ./internal/evaluate
```

## Run 1

2026-12-12. Raw output:

```text
E-014: candidates of ADR-0012; vibration at 1600 Hz with gravity, audio at 16000 Hz

K0
  V1 false alarms : 175 in 9.99 h = 17.52 per hour (95% upper 19.86); band/shaft 57, band/fault 47, band/harmonic 40, band/hf_noise 31
  detection       : shaft step 3/3 (0.1 s) [2 early] | tone step 3/3 (0.1 s) [2 early] | shaft ramp 10 s 3/3 (1.0 s) [2 early] | tone ramp 10 s 2/3 (3.3 s) [2 early] | shaft ramp 1 min 0/3 [2 early] | tone ramp 1 min 0/3 [2 early] | shaft ramp 10 min 3/3 (143.8 s) [2 early] | tone ramp 10 min 3/3 (88.1 s) [2 early] | shaft ramp 1 h 3/3 (278.2 s) [2 early] | tone ramp 1 h 3/3 (289.0 s) [2 early]
  audio           : A1 0 in 9.97 h, A2 0 in 9.97 h; tone 5/5 within 1 s (median 0.06 s)
  verdict         : fails: V1 at most 1 in 10 h; 10 s to 10 min ramps in time; nothing in the first 30 s

K1
  V1 false alarms : 25 in 9.99 h = 2.50 per hour (95% upper 3.49); band/shaft 9, band/fault 8, band/harmonic 6, band/hf_noise 2
  detection       : shaft step 3/3 (0.1 s) [2 early] | tone step 3/3 (0.1 s) [2 early] | shaft ramp 10 s 3/3 (1.0 s) [2 early] | tone ramp 10 s 3/3 (4.2 s) [2 early] | shaft ramp 1 min 3/3 (3.3 s) [2 early] | tone ramp 1 min 3/3 (21.2 s) [2 early] | shaft ramp 10 min 3/3 (24.7 s) [2 early] | tone ramp 10 min 3/3 (278.2 s) [2 early] | shaft ramp 1 h 3/3 (92.6 s) [2 early] | tone ramp 1 h 3/3 (2044.2 s) [2 early]
  audio           : A1 0 in 9.97 h, A2 11545 in 9.97 h; tone 5/5 within 1 s (median 0.06 s)
  verdict         : fails: V1 at most 1 in 10 h; nothing in the first 30 s; A1, A2 at most 1 in 10 h

K2
  V1 false alarms : 0 in 9.99 h = 0.00 per hour (95% upper 0.30); -
  detection       : shaft step 3/3 (0.7 s) | tone step 3/3 (0.7 s) | shaft ramp 10 s 3/3 (1.7 s) | tone ramp 10 s 3/3 (5.5 s) | shaft ramp 1 min 3/3 (3.9 s) | tone ramp 1 min 3/3 (24.7 s) | shaft ramp 10 min 3/3 (39.8 s) | tone ramp 10 min 0/3 | shaft ramp 1 h 0/3 | tone ramp 1 h 0/3
  audio           : A1 0 in 9.97 h, A2 10725 in 9.97 h; tone 5/5 within 1 s (median 0.18 s)
  verdict         : fails: 10 s to 10 min ramps in time; A1, A2 at most 1 in 10 h

K3
  V1 false alarms : 0 in 9.99 h = 0.00 per hour (95% upper 0.30); -
  detection       : shaft step 3/3 (0.7 s) | tone step 3/3 (0.7 s) | shaft ramp 10 s 3/3 (1.7 s) | tone ramp 10 s 3/3 (5.5 s) | shaft ramp 1 min 3/3 (3.9 s) | tone ramp 1 min 3/3 (24.7 s) | shaft ramp 10 min 3/3 (39.8 s) | tone ramp 10 min 3/3 (378.0 s) | shaft ramp 1 h 3/3 (954.0 s) | tone ramp 1 h 3/3 (2127.1 s)
  audio           : A1 0 in 9.97 h, A2 10725 in 9.97 h; tone 5/5 within 1 s (median 0.18 s)
  verdict         : fails: A1, A2 at most 1 in 10 h

K4
  V1 false alarms : 0 in 9.99 h = 0.00 per hour (95% upper 0.30); -
  detection       : shaft step 3/3 (0.7 s) | tone step 3/3 (0.7 s) | shaft ramp 10 s 3/3 (1.7 s) | tone ramp 10 s 3/3 (5.5 s) | shaft ramp 1 min 3/3 (3.9 s) | tone ramp 1 min 3/3 (24.7 s) | shaft ramp 10 min 3/3 (39.8 s) | tone ramp 10 min 3/3 (378.0 s) | shaft ramp 1 h 3/3 (954.0 s) | tone ramp 1 h 3/3 (2127.1 s)
  audio           : A1 0 in 9.97 h, A2 10725 in 9.97 h; tone 5/5 within 1 s (median 0.18 s)
  verdict         : fails: A1, A2 at most 1 in 10 h
```

## Observed vs expected

| | V1 false alarms | Steps within 2 s | Ramps 10 s to 10 min | 1 h ramps (recorded) | First 30 s | A1 / A2 | Audio tone | Verdict |
|---|---|---|---|---|---|---|---|---|
| K0 | 175 | yes | no (1 min 0/3) | noise | 2 per scenario | 0 / 0 | 5/5 | fails |
| K1 | 25 | yes | yes | noise | 2 per scenario | 0 / **11,545** | 5/5 | fails |
| K2 | **0** | yes (0.7 s) | no (tone 10 min 0/3) | 0/3 | none | 0 / **10,725** | 5/5 | fails |
| K3 | **0** | yes (0.7 s) | **yes** | **6/6** | none | 0 / **10,725** | 5/5 | fails on audio only |
| K4 | as K3 | | | | | | | as K3 |

**No candidate qualifies; by the rule, nothing changes in the engine.**

On vibration, K3 is what ADR-0012 hoped for: no false alarm in ten hours, every step within 0.7 s, every ramp from 10 s to an hour detected; the 10 min tone ramp and the 1 h ramps by drift (10 min tone at 378 s of 600; 1 h shaft at 954 s, tone at 2,127 s). The price is 0.6 s more latency on steps (persistence).

On audio, A2 breaks it. A2's noise level wanders by 15% with a period of about 3 s. To a spread estimated from **consecutive windows** (64 ms apart) that wander is invisible, so every swing of it is many sigma: 10,725 onsets in 10 hours from K1 on (K0, whose spread is measured around the mean, has none). The audio profile already has a 30 s time constant, so for audio K1 differs from K0 in the spread alone: the cause is that component. The difference-based spread was chosen from E-013, which used a steady noise; any real signal whose level wanders more slowly than a window but faster than the baseline will do the same. **That component is wrong as designed.** It is also the only one tested here that the vibration results do not need: K3 owes its slow-ramp detection to the reference and its quiet to persistence.

Cells to read with care: K0's and K1's 10 min and 1 h detections come with false alarms frequent enough to fall into the ramp by chance (as in E-012); they are not evidence. K2 to K4 have none, so theirs are.

Predictions:

- **P1** held: K1 at 2.5 per hour, catches the one-minute shaft ramps (and, here, the tone ones), does not qualify.
- **P2** held: persistence takes V1 from 25 onsets to none.
- **P3** half held: K3 catches every 10 min and 1 h ramp through drift; but K2 already caught the 10 min shaft ramp (at 40 s, by z-score), which P3 said it would not.
- **P4** was wrong, and that is the result: K3 fails on audio.
- **P5** held: K4 is K3 to the digit; removing the DC part changes nothing on these lines.

## What went wrong

- The difference-based spread was carried from E-013 into the candidates without asking what it does to a signal whose level wanders. E-013's noise did not wander; A2's does. The rule, which included audio on purpose, caught it.
- K0 reports 2 "early" onsets per scenario: those are the false alarms of its first 30 s, the same in every scenario because the seeds are. Not a harness error.

## Next

Run 2 of this experiment with one new candidate, **K5 = the 30 s time constant with the present spread (A without the difference-based spread) + B + C**, written down with predictions before it runs, the rule unchanged. If K5 qualifies, ADR-0012 is accepted with it; if not, the record says so.

## Run 2: plan (written before it runs)

**Candidate.** K5: time constant 30 s, the spread as it is (around the mean), persistence of 3 windows, the kept reference as in K3. The RMS stays with its DC part (D changed nothing in run 1). K0 is run again alongside as the check that nothing else moved.

**Rule.** Unchanged, as in ADR-0012.

**Predictions.**

- **Q1.** V1: at most 1 false onset in 10 hours. E-012's F1b (the same fast detector without persistence) had 21, in episodes of one or two windows.
- **Q2.** A1 and A2: none. For audio K5 is the audio profile plus persistence and the reference; the profile already has the 30 s time constant and none in 20 hours.
- **Q3.** Steps within 2 s (about 0.7 s); every 10 s ramp; the one-minute shaft ramps (F1b found them at 3.3 s).
- **Q4.** The one-minute tone ramp is where K5 fails: F1b found it in 1 seed of 3, persistence will not help, and the reference, smoothed over 30 s, crosses 1.5 later than the minute. So **K5 does not qualify**, by that one line.
- **Q5.** 10 min and 1 h ramps all found, by drift, at about the times of K3.

## What this will not show

Anything about real machines, whose level wanders with load and temperature: that decides whether a 1.5 ratio and a 20 s reference are usable, and it is for E-009 and E-006.

## Run 2

2026-12-12, plan and predictions committed at `8b37387` before the run; same harness with `e014Candidate("K5")` added, run as `AVENGE_CANDIDATES=K0,K5`. About 2.3 minutes. Raw output:

```text
E-014: candidates of ADR-0012; vibration at 1600 Hz with gravity, audio at 16000 Hz

K0
  V1 false alarms : 175 in 9.99 h = 17.52 per hour (95% upper 19.86); band/shaft 57, band/fault 47, band/harmonic 40, band/hf_noise 31
  detection       : shaft step 3/3 (0.1 s) [2 early] | tone step 3/3 (0.1 s) [2 early] | shaft ramp 10 s 3/3 (1.0 s) [2 early] | tone ramp 10 s 2/3 (3.3 s) [2 early] | shaft ramp 1 min 0/3 [2 early] | tone ramp 1 min 0/3 [2 early] | shaft ramp 10 min 3/3 (143.8 s) [2 early] | tone ramp 10 min 3/3 (88.1 s) [2 early] | shaft ramp 1 h 3/3 (278.2 s) [2 early] | tone ramp 1 h 3/3 (289.0 s) [2 early]
  audio           : A1 0 in 9.97 h, A2 0 in 9.97 h; tone 5/5 within 1 s (median 0.06 s)
  verdict         : fails: V1 at most 1 in 10 h; 10 s to 10 min ramps in time; nothing in the first 30 s

K5
  V1 false alarms : 0 in 9.99 h = 0.00 per hour (95% upper 0.30); -
  detection       : shaft step 3/3 (0.7 s) | tone step 3/3 (0.7 s) | shaft ramp 10 s 3/3 (1.7 s) | tone ramp 10 s 3/3 (5.5 s) | shaft ramp 1 min 3/3 (4.2 s) | tone ramp 1 min 3/3 (56.7 s) | shaft ramp 10 min 3/3 (183.4 s) | tone ramp 10 min 3/3 (378.0 s) | shaft ramp 1 h 3/3 (954.0 s) | tone ramp 1 h 3/3 (2127.1 s)
  audio           : A1 0 in 9.97 h, A2 0 in 9.97 h; tone 5/5 within 1 s (median 0.18 s)
  verdict         : QUALIFIES
```

K0 reproduces run 1 to the digit: nothing else moved.

| | V1 false alarms | Steps | Ramps 10 s to 10 min | 1 h ramps (recorded) | First 30 s | A1 / A2 | Audio tone | Verdict |
|---|---|---|---|---|---|---|---|---|
| K5 | **0** in 10 h | 3/3 each, 0.7 s | **all** | 6/6 | none | 0 / 0 | 5/5, 0.18 s | **qualifies** |

**K5 qualifies, and is the only candidate that does.** By the rule it becomes the default of both profiles.

Predictions:

- **Q1** held: no false onset in 10 hours on V1.
- **Q2** held: none on A1 or A2.
- **Q3** held: steps at 0.7 s, every 10 s ramp, the one-minute shaft ramps at 4.2 s.
- **Q4** was wrong, and the margin is thin: the one-minute tone ramp was found in all three seeds, by drift, at 56 to 58 s of the 60. A slightly gentler tone or a slower reference would miss it; the line was met, not cleared.
- **Q5** held: 10 min and 1 h ramps all found by drift, the tone at K3's times; the 10 min shaft ramp later than in K3 (183 s against 40 s), by drift rather than by z-score.

## Found after the decision

Making K5 the default broke one unit test, and the reason is a property of the design that this experiment did not measure: **after a short, strong event the drift holds the anomaly on for a while.** In the evaluator's unit test (a quiet room, a 3 kHz tone of amplitude 0.02 for 10 s, from 30 s to 40 s) the engine entered anomaly at 30.1 s and cleared at 78.5 to 78.7 s, in three seeds: **38.5 s after the tone stopped.** The tone lifts its band's smoothed level well above 1.5 times the reference, and with a time constant of 30 s the level takes that long to fall below 1.25 times. A second tone 20 s after the first was inside the same episode and raised no onset of its own. The test now spaces its tones 80 s apart and says why; the property is recorded in ADR-0012's trade-offs. It matters for recordings cut into short clips ([E-009](E-009-public-datasets.md)): an abnormal clip will hold the state into the next ones.
