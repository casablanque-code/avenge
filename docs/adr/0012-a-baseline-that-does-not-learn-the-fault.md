# ADR-0012: A baseline that does not learn the fault

**Status:** accepted, with candidate K5. Candidates and the rule that chooses between them were fixed here before they were implemented; the measurement is [E-014](../experiments/E-014-detector-candidates.md). Run 1: no candidate qualified (K3 passed every vibration line and failed on audio, through the difference-based spread). Run 2: K5, written down before it ran, qualified. Amends [ADR-0002](0002-statistics-not-machine-learning.md) (statistics stay; the single following baseline goes).

## Context

ADR-0002 accepted that "a slow drift is absorbed, which is a feature until the failure itself is the slow drift". Four measurements on a model of the reference sensor have since shown what that costs, and what else is wrong:

- **Slow faults are not seen.** A fault that grows over a minute or longer is never detected; after it has tripled, the engine is in anomaly in 0% of the windows ([E-010](../experiments/E-010-gradual-fault.md)).
- **It is the mean that absorbs them.** Over 10 minutes and an hour the baseline's mean follows the energy so closely that the deviation left is a fraction of a sigma; only over a minute does the spread also learn the drift ([E-013](../experiments/E-013-spread-learns-drift.md)). No threshold and no estimate of the spread can see a slow fault against a mean that follows it.
- **The vibration profile cries wolf.** 17.5 false onsets per hour on a steady signal, all from the bands, each one or two windows long ([E-011](../experiments/E-011-false-alarms.md)). Raising the thresholds stops them and loses most fast ramps; a 30 s time constant is the only setting that improves both, not far enough ([E-012](../experiments/E-012-false-alarm-causes.md)).
- **The RMS detector cannot see vibration under gravity**, because it works on the signal with its mean ([E-010](../experiments/E-010-gradual-fault.md)).

## Options considered

1. **Tune the numbers** (thresholds, time constant, bands). Measured in E-012: every setting trades false alarms against detection, and none fixes slow faults (E-013 says none can).
2. **A model** (ADR-0002's option 1). Still no labelled faults; still not explainable.
3. **Two baselines, and a fast detector that needs a fault to last.** The components, each motivated by one measurement:
   - **A. Fast detector, slower and steadier.** Time constant 30 s (E-012, F1b), and the spread estimated from window-to-window differences, which a ramp barely touches (E-013: keeps z at 4.6 where the present spread lets it fall to 1 on a one-minute ramp).
   - **B. Persistence.** The fast detector enters anomaly only after its z-score has been above the threshold for 3 consecutive windows. False episodes last one or two windows (E-011); a fault that is there stays there. Costs two windows of latency (0.64 s for vibration, 0.13 s for sound).
   - **C. A reference that does not follow.** Each channel (RMS, each band) learns a reference level over the first 20 s and keeps it. A slowly smoothed level (time constant 30 s) is compared with it; the channel is in **drift** when the smoothed level is at least 1.5 times the reference, and leaves drift below 1.25 times. A ratio, not a z-score: E-013 shows the spread is the wrong yardstick for slow change, and "50% more energy in this band than at commissioning" is a statement an operator can check. The reference never adapts; only a restart relearns it (an explicit relearn is still open, [E-007](../experiments/E-007-living-room-model.md)).
   - **D. RMS without the DC part.** The RMS detector, fast and reference, uses the window with its mean removed, as the bands already do. A change of tilt or of the static load is then no longer reported; that is recorded as a limit.

## Decision

**K5**: component A without the difference-based spread (a time constant of 30 s for the fast detector, the spread measured around the mean as before), B (persistence of 3 windows) and C (a reference per channel kept from the first 20 s, drift at 1.5 times, cleared below 1.25 times). It is the default of both profiles; the options stay off in `sensor.DefaultSensorConfig`, the engine's low-level default, which the profiles extend. Component D (RMS without the DC part) changed nothing on any line and is not used; the difference-based spread failed on a wandering background and is not used either.

How it was chosen: E-014 measures the candidates built cumulatively from option 3: **K1** = A, **K2** = A+B, **K3** = A+B+C, **K4** = A+B+C+D, against **K0**, the engine as it is.

The rule, fixed now:

A candidate **qualifies** if, on the vibration profile at 1,600 Hz with the reference-sensor model and the harnesses as committed:

1. E-011's line on V1: at most 1 false onset in 10 hours;
2. E-010's line: every step detected within 2 s; every 10 s, 1 min and 10 min ramp, both kinds, all three seeds, detected before the ramp is complete (an onset that the candidate's own no-fault control does not have); no onset in the first 30 s;
3. on the audio profile: E-011's A1 and A2 at most 1 false onset in 10 hours each, and a 3 kHz tone of 0.004 over the quiet room (E-002's background) still detected within 1 s in all of five seeds.

If several qualify, the one with the fewest components is chosen. If none qualifies, nothing changes in the engine, and this record says why. The chosen candidate becomes the default of both profiles, and E-010 and E-011 get their run 2 on it.

## Trade-offs

- More state per channel (a reference, a smoothed level, a difference-based spread, a persistence counter): a few numbers each, no allocation.
- A drift alarm, once raised, stays until the level falls back or the engine restarts. For a degrading machine that is the point. For a room that changes for good (E-007), it is the same limit as today, and now on purpose.
- The reference is only as good as the first 20 s. Started on a machine that is already faulty, the engine learns the fault as normal: the same limit as today, more permanent. Keeping the reference across restarts, so that a restart does not relearn it, is the next step, not part of this decision.
- Without the DC part, the RMS detector stops reporting a change of tilt or static load.
- Persistence makes every onset two windows later: 0.64 s for vibration at 1,600 Hz, 0.13 s for sound.
- **After a short, strong event the drift holds the anomaly on.** A 10 s tone in a quiet room kept the engine in anomaly 38.5 s after it stopped, and a second event in that time is part of the same episode (found after the decision, [E-014](../experiments/E-014-detector-candidates.md#found-after-the-decision)).
- The one-minute tone ramp of E-010 is caught at 93 to 97% of its length: the line is met, not cleared.
- The RMS detector is still blind to vibration under gravity: D was measured and changed nothing that the rule judges, so it was left out.

## How to test it

[E-014](../experiments/E-014-detector-candidates.md) as described in Decision; after the change, E-010 and E-011 run 2 with their committed pass lines. Real data later: E-009 (public recordings) and E-006 (the bench) are where the 1.5 ratio and the 20 s reference meet machines whose level wanders with load and temperature.

## Revisit when

Real recordings show the reference raising drift alarms on machines that are fine (level wandering with load or temperature), or the ratio missing faults that the band z-scores of the fast detector see.
