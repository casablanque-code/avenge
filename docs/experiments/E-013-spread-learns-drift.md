# E-013: does the spread learn the drift?

**Question:** when a band's energy rises slowly, does the band detector miss it because its estimate of the spread grows with the lag of its own mean (so the z-score stays small however far the energy has moved), and would a spread estimated from window-to-window differences stay put?
**Level:** S
**Status:** run 1 done. Pass line and predictions were committed before the harness existed (commit `759755a`). Refuted for slow faults: over 10 minutes and an hour the **mean** follows the energy and there is no deviation left to detect; the spread learns the drift only for a one-minute shaft ramp.
**Hypotheses:** H10 (mechanism)

## Why this one

[E-012](E-012-false-alarm-causes.md) ended with arithmetic, not a measurement: a detector whose spread is an exponential average of squared deviations from its own lagging mean should, under a steady ramp, learn the lag as spread, and its z-score should settle below 1. If that is true, no threshold can catch a slow fault and the fix is structural. If it is false, the fix is somewhere else. [ADR-0012](../adr/0012-a-baseline-that-does-not-learn-the-fault.md) is decided on this.

## Setup

- The band detector of the engine (`anomaly.BandDetector`, vibration-profile configuration: 10 windows learned, factor 0.1 per window, enter 4.0) fed directly, window by window, with the power spectrum of E-010's model of the reference sensor (1,600 Hz, 512-point windows, DC removed per window as the worker does).
- Faults as in E-010, with gravity: the **tone** (0 to 0.02 g at 230 Hz, `fault` band) and the **shaft** (×1 to ×3, `harmonic` band, where the 50 Hz line falls), ramps of 1 min, 10 min and 1 h, seeds 1 to 3.
- Recorded in the watched band, in the last 10% of each ramp:
  - **z** as the engine computes it;
  - **z frozen**: the same deviation from the engine's lagging mean, divided by the spread the engine had just before the fault began (what the z would be if the spread had not moved);
  - the **spread ratio**: the engine's spread divided by that pre-fault spread;
  - **z diff**: the deviation divided by a spread estimated alongside, outside the engine, from differences of consecutive windows (the square root of an exponential average, same factor, of half the squared difference), which a slow ramp barely touches.

## Pass line (written before the first run)

The mechanism is **confirmed** if, in every ramp of 10 min and 1 h, for both faults and all seeds, in the last 10% of the ramp:

- the median **z** is below 1.5, while
- the median **z frozen** is above 4 (the threshold): the energy has moved far enough to be detected against the spread of normal operation, and
- the median **spread ratio** is above 2.

It is **refuted** if the median z frozen is below 4 there (the deviation itself is small: the lagging mean, not the spread, does the absorbing), or if z is above 1.5.

For the difference-based spread: recorded, not judged. If its z stays above 4 where the engine's does not, it is a candidate for ADR-0012; if not, it is not.

## Predictions

Written while setting up this file, and they disagree with the arithmetic at the end of E-012: with a time constant of 3.2 s, the engine's mean lags a ramp by the slope times 3.2 s. Over an hour that is about 0.1% of the whole change, over 10 minutes about 0.5%, over a minute about 5%. A lag that small may be within the noise, and then it is the **mean** that absorbs the fault, not the spread.

- **P1.** For 1 h ramps the mechanism is **refuted** in the sense of the pass line: z frozen stays below 4, because the mean follows the energy almost exactly.
- **P2.** For 10 min ramps: undecided.
- **P3.** At 1 min the spread does grow (ratio above 2) and z is held near or below 1.5: there the arithmetic of E-012 applies.
- **P4.** z diff is no better than z frozen: whatever spread is used, a deviation from a mean that keeps up is small.

If P1 holds, the conclusion for ADR-0012 is that no estimate of the spread fixes slow faults; only comparing with a reference that does not follow the signal can.

## Commands

```
cd edge
AVENGE_EXPERIMENT=spread-drift go test -count=1 -run TestExperimentSpreadLearnsDrift -v ./internal/evaluate
```

## Run 1

2026-12-12, same machine as [E-012](E-012-false-alarm-causes.md) (i5-8365U, WSL2, Go 1.27.0), harness `TestExperimentSpreadLearnsDrift` committed with this result, plan at `759755a`. Deterministic given the seeds. Raw output:

```text
E-013: band detector of the vibration profile at 1600 Hz (window 512, alpha 0.10, enter 4.0); last 10% of each ramp, medians
fault  ramp    seed        z  z frozen spread x   z diff     verdict
tone   1 min      1     0.80      1.43     1.76     1.06     refuted
tone   1 min      2     0.63      1.18     2.16     1.03     refuted
tone   1 min      3     0.89      1.95     2.30     1.54     refuted
tone   10 min     1     0.03      0.03     1.19     0.03     refuted
tone   10 min     2     0.19      0.32     1.55     0.19     refuted
tone   10 min     3     0.21      0.29     1.34     0.21     refuted
tone   1 h        1     0.01      0.02     1.09     0.01     refuted
tone   1 h        2    -0.01     -0.01     1.49    -0.01     refuted
tone   1 h        3     0.05      0.06     1.38     0.04     refuted
shaft  1 min      1     0.95      3.90     4.11     4.64     refuted
shaft  1 min      2     0.98      5.82     5.93     4.65   confirmed
shaft  1 min      3     1.01      4.78     4.69     4.74   confirmed
shaft  10 min     1     0.37      0.38     1.02     0.42     refuted
shaft  10 min     2     0.36      0.52     1.47     0.40     refuted
shaft  10 min     3     0.42      0.52     1.22     0.47     refuted
shaft  1 h        1     0.07      0.06     0.94     0.08     refuted
shaft  1 h        2     0.10      0.13     1.28     0.11     refuted
shaft  1 h        3     0.10      0.11     1.05     0.11     refuted
```

*z*: the engine's band z-score. *z frozen*: the deviation from the engine's mean over the spread just before the fault. *spread x*: the engine's spread over that pre-fault spread. *z diff*: the deviation over the difference-based spread. Medians over the windows in the last 10% of the ramp. The verdict is the pass line's, per row.

## Observed vs expected

| Ramp | Pass line (every row: z below 1.5, z frozen above 4, spread above 2x) | Verdict |
|---|---|---|
| 10 min, both faults, 3 seeds | z frozen 0.03 to 0.52, spread 1.0 to 1.6x | **refuted** in all six rows |
| 1 h, both faults, 3 seeds | z frozen -0.01 to 0.13, spread 0.9 to 1.5x | **refuted** in all six rows |
| 1 min (not judged by the pass line) | shaft: z about 1.0 against z frozen 3.9 to 5.8, spread 4.1 to 5.9x; tone: z frozen 1.2 to 2.0 | spread mechanism in 2 of 3 shaft rows |

**The mechanism of E-012 is refuted for slow faults.** In the last tenth of a 10-minute or one-hour ramp the band's energy is barely above the engine's mean at all: measured against the spread of normal operation, the deviation is a fraction of one sigma. The mean follows the fault. No estimate of the spread can make a z-score out of a deviation that is not there; a difference-based spread gives the same small numbers (z diff 0.0 to 0.5).

Where the spread does learn the drift is the middle: a shaft ramp of one minute leaves a deviation of 4 to 6 pre-fault sigma, and the engine's spread has grown 4 to 6 times, so its z sits at 1.0. A difference-based spread would have kept z at 4.6 to 4.7 there, just above the threshold.

Predictions:

- **P1** held: at 1 h the mean follows (z frozen 0.13 at most).
- **P2** (undecided) came out the same way as P1: at 10 min the mean follows too.
- **P3** held for the shaft: at 1 min the spread grows 4 to 6 times and holds z at 1. For the tone it held only half: the spread grew about twice, but the deviation was small anyway (z frozen 1.2 to 2.0).
- **P4** held: z diff is close to z frozen everywhere; a better spread recovers the deviation that exists, no more.

## What this means for ADR-0012

- A fault that grows over minutes to hours is absorbed by the **mean**. Only a comparison with a reference that does not follow the signal (learned at commissioning and kept) can see it.
- The spread learning the drift is real but matters only for ramps comparable to a few time constants. Estimating the spread from window-to-window differences fixes that band of speeds; it is a secondary change.
- The arithmetic at the end of E-012 was right about the spread and wrong about what decides slow faults. It is corrected there by a pointer to this result.

## What went wrong

The E-012 reasoning was written as a likely explanation and nearly went into the ADR as one. Writing the predictions for this file, with numbers for the lag, showed the doubt before the data did; the data then settled it. Recorded in [LAB-NOTES](../LAB-NOTES.md).

## What this does not show

Anything beyond the band detector of the vibration profile on this model. The RMS detector is left out: under gravity it is blind for another reason ([E-010](E-010-gradual-fault.md)).
