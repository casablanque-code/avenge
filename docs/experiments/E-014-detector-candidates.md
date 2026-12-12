# E-014: candidates for a baseline that does not learn the fault

**Question:** which of the detector designs proposed in ADR-0012 passes the false-alarm line of E-011 and the detection line of E-010 at the same time, without making the audio profile worse?
**Level:** S
**Status:** planned. The candidates and the rule are in [ADR-0012](../adr/0012-a-baseline-that-does-not-learn-the-fault.md), committed before any of them is implemented.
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

## Setup, commands, runs

Filled in once the candidates are implemented. The implementation adds the components as options of `anomaly.Config`, `anomaly.BandConfig` and `sensor.SensorConfig`, off by default, so K0 stays the engine as it is and the allocation guards keep running on it.

## What this will not show

Anything about real machines, whose level wanders with load and temperature: that decides whether a 1.5 ratio and a 20 s reference are usable, and it is for E-009 and E-006.
