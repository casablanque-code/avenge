# A.V.E.N.G.E: research notes

Short version: we are testing whether you can listen to a machine at the edge, keep only the verdict, and still know afterwards what happened. This file says what we believe, what we have actually shown, and where the line between the two runs. If a claim is not backed by something you can re-run, it is marked as such. Nobody is trying to impress you here.

## 1. What this is

**Area:** applied systems R&D, edge computing, industrial signal analytics.
**Artifact:** a public, runnable proof of concept: a Go edge engine and a separately deployable ingestion and dashboard stack.
**Signals:** vibration (serial sensor) and sound (microphone).

The engine takes fixed-size windows of signal, computes features (RMS, spectrum, frequency bands), scores them against a baseline it learns by itself, keeps a single anomaly state, and publishes compact MQTT messages. The core stack stores them and draws them. That is the whole machine.

## 2. The itch

Continuous monitoring produces a continuous stream. Shipping every raw sample to a central system costs bandwidth and makes the analysis hostage to the network. Central processing is still the right answer in plenty of places; this is not a crusade. The engineering question is narrower:

> Can useful features and an anomaly state be computed at the edge, sent as a few hundred bytes, and still leave enough on record to investigate later?

This is an architecture question, not a belief that the edge always wins.

## 3. Hypotheses and where they stand

Statuses are deliberately blunt. **Supported** means a recorded test passed on the data named in the last column. It does not mean "works in general".

| ID | Hypothesis | Status | Evidence |
|---|---|---|---|
| H1 | Summaries cut upstream volume by orders of magnitude compared with raw samples | **Estimated, not measured.** A telemetry message is 177 bytes of JSON per 10,240 samples (vibration profile); with MQTT framing that is roughly 150 times less than the 3-byte serial samples, and about 1,500 times less than 16-bit sound over the same 10 s. This is arithmetic. | [E-001](experiments/E-001-data-reduction.md) (planned) |
| H2 | A statistical detector finds defined deviations in synthetic signals | **Supported on synthetic data.** Detection limit depends on the noise floor of the band, not on the tone alone. | [E-002](experiments/E-002-tone-sweep.md) |
| H3 | The per-window path does not allocate after start-up | **Supported on one machine.** Zero allocations per window, enforced by tests. Needs a repeat on the target device. | [E-003](experiments/E-003-hot-path.md) |
| H4 | Edge and core deploy independently | **Partly.** End-to-end test runs both on one host. Separate hosts and broker outages not yet exercised. | `tests/e2e/run.sh`, [E-005](experiments/E-005-broker-outage.md) (planned) |
| H5 | The message schema is enough to review an incident afterwards | **Partly.** An anomaly event names its source and band and reaches the database. Tracing an injected event to a dashboard row on real input is not done. | `tests/e2e/run.sh`, [E-004](experiments/E-004-laptop-microphone.md) (planned) |
| H6 | The audio profile works on a real room, not only on generated sound | **Not tested.** Only synthetic sound so far. The laptop microphone is next. | [E-004](experiments/E-004-laptop-microphone.md) (planned) |
| H7 | A wrong sample rate is caught while running | **Supported on live-paced synthetic pipes.** Not yet seen on real hardware. | unit tests, [LAB-NOTES](LAB-NOTES.md) |
| H8 | The engine copes with a background that is not steady | **Not supported in simulation.** A lasting change keeps it in anomaly until restart; a non-stationary background produces onsets. Real rooms not yet tried. | [E-007](experiments/E-007-living-room-model.md), [E-004](experiments/E-004-laptop-microphone.md) (planned) |
| H9 | The detectors find real faults in real recordings made by others, at a false-alarm rate we can state | **Not tested.** No public recording has been fed to the engine yet. Steady machines (fan, pump) are the expected fit; valve and slide rail are expected to fail. | [E-009](experiments/E-009-public-datasets.md) (planned) |
| H10 | The engine notices a fault that grows gradually, not only one that appears at once | **Supported on a model of the reference sensor**, since ADR-0012. Before it, nothing that took a minute or more was seen: the baseline's mean followed the fault (E-013). With the kept reference every ramp from 10 s to an hour is detected, the slow ones by drift; the one-minute tone ramp only just (at 93 to 97% of it). Not yet on real data. | [E-010](experiments/E-010-gradual-fault.md) (runs 1, 2), [E-013](experiments/E-013-spread-learns-drift.md), [E-014](experiments/E-014-detector-candidates.md) |
| H11 | On a steady signal the engine raises at most one false alarm in ten hours | **Supported on models** for both profiles, since ADR-0012: none in 10 h on any background. Before it the vibration profile raised 17.5 per hour (E-011 run 1), cut by a 30 s time constant and removed by asking for three windows in a row (E-012, E-014). Not yet on real data. | [E-011](experiments/E-011-false-alarms.md) (runs 1, 2), [E-012](experiments/E-012-false-alarm-causes.md) |

A result counts as demonstrated only when the test and its outcome are written down.

## 4. The evidence boundary

This is the part where it is easy to cheat, so here it is in plain words.

**Version 1.** A first version of A.V.E.N.G.E was built, validated on vibration hardware, and sold. That work was done under NDA. Its details, data and configuration cannot be published, and this repository contains none of it.

**Version 2 (this repository).** A new, open-source implementation. The decision for it is the opposite: every experiment is published, with its configuration, so anybody can repeat it. Vibration experiments on real sensors are coming. The microphone is next, and numbers for it will appear here.

What that means for you as a reader:

- **Publicly reproducible.** Code, architecture, synthetic input, commands, tests and recorded experiments in this repository. Evidence levels `S` (synthetic) and, once they exist, `B` (bench hardware).
- **Context only.** The claim that version 1 was validated on hardware. You cannot check it. Treat it as background about where the ideas come from, not as evidence for anything in this repository.
- **Not claimed at all.** General fault-detection accuracy, safety certification, behaviour at arbitrary sensor counts, performance on any device we have not measured, anything about sound on real rooms until E-004 is done.

We only publish a hardware, performance or reliability claim when it is both permitted by the NDA and backed by evidence that can be shared. When we cannot, we say nothing rather than hint.

### Evidence levels

| Level | Meaning |
|---|---|
| `S` | Synthetic signal, fixed seed, anyone can reproduce it |
| `B` | Bench hardware, public data and configuration |
| `P` | Real recordings made by others, public data (for example MIMII, NASA IMS). The labels are not ours; the stream built from clips is |
| `F` | Field deployment, public data |
| `N` | Under NDA, unverifiable by readers, never used as evidence here |

## 5. How we run an experiment

Decide the pass line before looking at the data. Then write down, per experiment ([template](experiments/TEMPLATE.md)): the source revision, OS, CPU and Go version, profile, sample rate, window and thresholds, the signal and its seed or a description of the recording, duration, the exact commands, the raw output, the expected and the observed result, and everything that went wrong. Keep synthetic and physical results in separate files. Failed and inconclusive runs stay in the record.

When the truth is known per stretch of a recording (a public dataset, a stream built from labelled clips), the numbers are computed by `avenge-eval` under rules fixed before any data ([ADR-0011](adr/0011-score-the-detector-offline-against-labelled-segments.md)), not read off the console.

The index and the rules: [docs/experiments/](experiments/README.md).

## 6. Known limits

- Synthetic signals are cleaner than any real machine or room. They test the logic, not the world.
- A z-score against a learned baseline is sensitive to start-up conditions, drifting load and non-stationary signals. The engine learns the first seconds as normal: start it while things are normal.
- **Slow change is measured against the first 20 seconds** ([ADR-0012](adr/0012-a-baseline-that-does-not-learn-the-fault.md)). A level 1.5 times what it was then is reported as drift; the reference is kept until the engine restarts and never relearned. Started on a machine that is already faulty, the engine takes the fault as normal for good. On real machines whose level wanders with load or temperature, the 1.5 ratio may raise drift alarms that are not faults: not yet measured.
- **After a short, strong event the engine stays in anomaly for a while**: 38.5 s after a 10 s tone in a quiet room, while the smoothed level falls back ([E-014](experiments/E-014-detector-candidates.md#found-after-the-decision)). A second event in that time is part of the same episode.
- **False alarms are measured only on models.** None in 10 hours per background since ADR-0012 ([E-011](experiments/E-011-false-alarms.md), run 2); before it the vibration profile raised 17.5 per hour. Real noise is neither white nor steady.
- **The RMS detector cannot see vibration on an axis that carries gravity.** It works on the signal including its mean, so on a real Z axis (1 g) a doubling of a 30 mg vibration moved its z-score to at most 1.2 to 1.8 instead of 22 ([E-010](experiments/E-010-gradual-fault.md)). The band detectors remove the mean and carry the detection alone.
- **The baseline does not relearn while the engine is in anomaly.** A lasting change in the sound (a fan switched on, a television) keeps the engine in anomaly until it is restarted; this is by design (a degrading machine must not be accepted as normal) and is a limit nonetheless ([E-007](experiments/E-007-living-room-model.md)).
- The tool detects "different from what it learned" in loudness and in three frequency bands. It suits steady machine sounds; speech and television are outside what it is for.
- A transition to anomaly is not a diagnosis. It says "different from what I learned", not "bearing outer race".
- What a tone has to look like to be noticed is set by the noise floor in its band, not by the tone alone ([E-002](experiments/E-002-tone-sweep.md)).
- Laptop microphones apply gain control and noise suppression that change the signal. See the setup notes in [OPERATIONS.md](OPERATIONS.md).
- The serial protocol carries no clock. Time and frequencies rest on the configured sample rate, which the engine checks at run time but cannot know in advance ([ADR-0008](adr/0008-trust-the-sample-rate-then-verify-it.md)).
- MQTT QoS 1 is not durable application-level delivery. What is lost when the broker is gone is not yet measured ([E-005](experiments/E-005-broker-outage.md)).
- Resource numbers exist for one x86 machine. Nothing is claimed for a Raspberry Pi until it is measured on one.

## 7. Decisions

Significant decisions are written down as short records with their alternatives, trade-offs, a way to test them and the conditions under which we would reverse them: [docs/adr/](adr/README.md).

## 8. Where it stands

A.V.E.N.G.E v2 is a working public proof of concept for streaming vibration and sound processing, statistical anomaly detection with one combined state, summary telemetry, and an ingestion path from sensor to dashboard. The edge side is tested on synthetic data and, for sound, through a stand-in capture tool. Real sensors and a real microphone are the next thing to do, and the next thing to write down, including whatever breaks.

The mistakes made so far are in [LAB-NOTES.md](LAB-NOTES.md). They are part of the evidence.
