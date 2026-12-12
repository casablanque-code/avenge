# E-013: does the spread learn the drift?

**Question:** when a band's energy rises slowly, does the band detector miss it because its estimate of the spread grows with the lag of its own mean (so the z-score stays small however far the energy has moved), and would a spread estimated from window-to-window differences stay put?
**Level:** S
**Status:** planned. Pass line written before the harness exists.
**Hypotheses:** H10 (mechanism)

## Why this one

[E-012](E-012-false-alarm-causes.md) ended with arithmetic, not a measurement: a detector whose spread is an exponential average of squared deviations from its own lagging mean should, under a steady ramp, learn the lag as spread, and its z-score should settle below 1. If that is true, no threshold can catch a slow fault and the fix is structural. If it is false, the fix is somewhere else. ADR-0012 (not written yet) is decided on this.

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

Not yet.

## What this will not show

Anything beyond the band detector of the vibration profile on this model. The RMS detector is left out: under gravity it is blind for another reason ([E-010](E-010-gradual-fault.md)).
