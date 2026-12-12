# Lab notes: what went wrong, and what it taught us

This is where we write down being wrong. Every entry below is something that really happened in this repository, in roughly the order we hit it. The fixes are in the [CHANGELOG](../CHANGELOG.md); the lessons are here, because a lesson that lives only in someone's head is a bug waiting for its second occurrence.

A measuring instrument has one unforgivable failure mode: giving a confident wrong answer without saying so. Most of what follows is us finding that mode in our own code.

---

## The 1600 Hz trap

**What we shipped.** `edge/.env.example` came with `SENSOR_SAMPLE_RATE=1600` switched on, because the reference sensor runs at 1600 Hz. The simulator in the README runs at 1000 Hz. Copy the example, follow the README, and the engine computes every frequency as if the signal were 1.6 times faster than it is.

**What happened.** Nothing crashed. Bands shifted, time stretched, the dashboards looked entirely plausible. The only thing wrong was every number.

**How we found it.** In review, reading the profile code, not by an alarm. The serial protocol carries no clock, so the engine had no way to know. We built a check that measures how fast samples actually arrive and compares it with the configured rate.

**Its first victim was the author's own `.env`.** The check did fire: one line, around twelve seconds in, between rows of events. It was not noticed. The author asked, reasonably, why nothing had said anything. Nothing had said nothing; it had said something quietly, which in a data stream is the same.

**What we changed.** The warning became a box, shown at the first measurement. The summary at the end states the outcome of the check and prints the real run time next to the number of samples, so "38.9 s" next to a minute of wall clock is hard to miss. The example no longer pre-sets a rate, and serial input refuses to start without one. See [ADR-0008](adr/0008-trust-the-sample-rate-then-verify-it.md).

**The lesson.** A safety net nobody sees is not a safety net. And a default that is right for the hardware is wrong for the simulator; one of them has to be told.

---

## Nine windows

**What we saw.** A minute of synthetic sound, about 937 windows of 64 ms. The summary said `Windows: 9`. On the vibration run it said `Anomalous 3/3 (100%)`.

**What it was.** The counter went up once per event received, and events are only emitted on a telemetry flush or a change of state. We had named a count of events "windows" and then printed percentages of it. The detector was fine. The label lied.

**What we changed.** The worker counts windows itself. The summary now shows windows processed, windows in anomaly, windows above the warning level, and events shown, each named after what it counts.

**The lesson.** Names are claims. Any number that will end up in an experiment record has to come from the thing it is named after, or the record is decoration.

---

## The detector that couldn't hear

**What we saw.** A faint 3 kHz tone in a quiet room. It barely moved the overall RMS (about 4 percent), but the combined score read +11.8 sigma in the high band and the severity said critical. In the event stream there was no `onset`. There were only `CLEAR` events, some of them with no onset before them.

**What it was.** Two definitions of "anomaly" were living in one program. Severity came from the combined score of the RMS and every frequency band. The `onset` and `clear` events came from the RMS detector alone. A tonal fault that does not raise the RMS was visible in the telemetry every ten seconds and invisible to anyone watching events. The `CLEAR` rows were severity downgrades of the RMS detector, published under the wrong name.

**The awkward part.** The architecture document already listed this as a known limitation. Writing a limitation down is honest. It is also not a fix.

**What we changed.** One combined state: the engine is in anomaly while the RMS detector or any band detector is. Onset and clear are changes of that state, they say which signal and which band caused it, and telemetry `is_anomaly` means the same thing. See [ADR-0006](adr/0006-one-combined-anomaly-state.md).

**The lesson.** Two definitions of the same word will disagree, usually at the worst moment. A known limitation in the docs is a debt with a friendly face.

---

## The tone that wasn't there

**What we did.** To test the fix above we added a tone of amplitude 0.012 to the existing noisy ambient model. The test expected one onset. It got none.

**The tempting move.** Lower a threshold until the test passes. We did not touch a threshold. We swept the tone amplitude instead ([E-002](experiments/E-002-tone-sweep.md)).

**What the sweep said.** In that noise, detection starts around 0.015 to 0.020, an RMS rise of 9 to 15 percent. In a quiet room with a low noise floor, 0.003 is enough, an RMS rise of 1 percent. The tone was not too weak. The test background was too loud for the claim we wanted to test, because what a band detector can see depends on the noise in that band.

**What we changed.** The test got its own background, a quiet room, and the experiment now records both. "Detects a tone" is not a statement until it says "over this noise floor".

**The lesson.** Do not tune the detector to pass a test you wrote five minutes ago. Measure, then decide whether the detector or the test is wrong.

---

## A release that was only half a release

**What happened.** The first attempt at 0.3.1 produced a tag, a release page on GitHub, and no image. The package on ghcr.io stayed at 0.3.0.

**Why.** Three small things, none of them dramatic.

- Cutting a release means editing the CHANGELOG in three places: rename `[Unreleased]` to the new version, keep a fresh empty `[Unreleased]`, fix the two link lines at the bottom. The repository's checks insist on all three. Two of them were missed.
- Those edits were committed straight to `main`. CI skips pushes that only touch Markdown, so nothing was red.
- The tag was then created from the GitHub release form. That makes a lightweight tag and a release page, and starts the pipeline, whose first job runs the same checks. They failed on the tagged commit, so the image build never started. The page existed anyway, because it had been made by hand: the pipeline creates it only as the last step.

**What we changed.** The tag was recreated on a commit that passes the checks. A script now does the three CHANGELOG edits and refuses to run on an empty `[Unreleased]`, another runs the pipeline's checks locally before you tag, a small workflow runs the repository checks on Markdown-only pushes, and the whole procedure is written down in [RELEASING](RELEASING.md). Nobody had written the steps down; that was the actual bug.

**The lesson.** A release process that depends on remembering three edits will fail at the first release made by someone in a hurry, and that someone is always us. If a step can be forgotten, it should be a script. And a failure that only shows on the tag run is a failure in the wrong place: it should have been red on the pull request.

---

## Tests that CI never ran

**What we found.** While adding tests for the new scorer we looked for the CI step that would run them. There was none. The test step ran `go test ./internal/...`; everything under `edge/cmd/` (the check that `--help` describes every setting of `edge/.env.example`, the recording tests, the run report, the input flag combinations, about 1,100 lines of tests of the `avenge` wizard) ran only when somebody typed `go test ./...` by hand. [TESTING](TESTING.md) listed several of them as what CI checks.

**Why nobody noticed.** The tests passed whenever they were run, so nothing was ever red. A check that cannot fail in the place where you look for failures looks exactly like a check that passes.

**What we changed.** A CI step runs `go test -race ./cmd/...`. The commands' tests had never run under the race detector; if it finds something, that goes here.

**The lesson.** A test protects what the pipeline runs, not what the repository contains. When a document says "CI checks X", there should be a line in the workflow you can point at.

---

## Twenty alarms an hour, and detections that were not

**What we did.** E-010 asked whether the engine notices a fault that grows slowly. Its pass line and predictions were committed before the harness existed. The signal is a model of the reference sensor as it really is: 1 g of gravity on the Z axis, a 30 mg shaft vibration, sensor noise and the 3.9 mg step of the ADXL345. Until then every vibration test used the simulator, whose shaft vibration is 1 g.

**What we saw first.** Ramps of a minute, ten minutes and an hour all "detected", at 19.6 s, 209.0 s and 2.6 s for seeds 1, 2 and 3. The same three numbers for every ramp and for both kinds of fault.

**What it was.** A detection that does not depend on the fault is not a detection. A control run without any fault, with the same noise, raised its onsets at exactly those moments. The engine raises 17 to 21 onsets an hour on a steady machine with nothing wrong, so any segment a few minutes long contains one. The evaluator attributes an onset to a segment; it cannot say what caused it.

**What the control then showed.** Steps: seen at once. A threefold rise over 10 s: mostly seen. Anything over a minute or longer: absorbed by the baseline, with the engine in anomaly in 0% of the windows after the fault had fully grown. And the RMS detector, which sees gravity as part of the signal, never reacted to a vibration step at all (z at most 1.2 to 1.8, against 22 without gravity).

**The lesson.** Two of them. A detector tested only on a simulator whose signal is thirty times larger than a real one has not been tested on the noise it will meet. And when the time between false alarms is shorter than the segment you score, an onset inside the segment proves nothing: score against a control.

---

## A helper script named after the standard library

**What happened.** A pull request that changed nothing in Python failed in CI: the simulator died at its first line, with `module 'inspect' has no attribute 'signature'`. The end-to-end job then fed the engine nothing and failed on missing data.

**What it was.** Since the first commit of the simulator, its folder held a small ASCII viewer called `inspect.py`. Python puts a script's own folder first on its import path, so for `signal_generator.py` that file *was* the standard `inspect` module. Nothing in 3.12 needed `inspect` on the way to generating samples, so for months nothing broke; the runners moved to 3.14, whose `argparse` imports it while building the parser. Reproduced locally on 3.12 with a script that defines a dataclass.

**What we changed.** The viewer is `show_signal.py`, and the repository checks now fail on any Python file named like a standard library module.

**The lesson.** A name can be a dependency. The bug was latent from the first day and needed only someone else's upgrade to go off; the red build was in our pull request, the cause was not.

---

## An explanation that nearly became a decision

**What happened.** E-012 ended with a neat piece of arithmetic: under a ramp, the band detector's spread learns the lag of its own mean, so its z-score settles below 1 and no threshold can catch a slow fault. It was labelled "not tested", and the plan was to build ADR-0012 on it.

**What stopped it.** Writing the predictions for the test (E-013) with actual numbers. With a time constant of 3.2 s the mean lags an hour-long ramp by about 0.1% of the whole change: there is almost no deviation for a spread to swallow. The predictions were written against the arithmetic, before any data. The data agreed with the predictions: for 10-minute and hour-long ramps the deviation is a fraction of a sigma; the spread mechanism exists only for a one-minute ramp.

**The lesson.** A mechanism that explains the result you have is not yet the mechanism. Putting numbers on it before the test is cheap, and it was the numbers, not the test, that raised the doubt first.

---

## The fix that worked on the wrong signal

**What happened.** ADR-0012's candidates were judged on the vibration model and, by a rule written beforehand, also on two audio backgrounds. On vibration, K3 did everything: no false alarm in ten hours and every ramp up to an hour detected. On the audio background whose noise level wanders by 15% every three seconds, it raised ten thousand false onsets.

**Why.** One component, a spread estimated from consecutive windows, was taken from E-013, where the noise was steady. A wander slower than a window and faster than the baseline is invisible to it, so every swing looks like many sigma.

**What saved it.** The rule included audio when nothing suggested audio would be a problem. Had the candidates been judged on the signal they were designed for, K3 would be the default now.

**Also found on the way.** A unit test of persistence, before any run: while the detector counted the windows that would confirm a step, the baseline learned the step from those very windows, and a step held for three windows was never entered.

---

## Small victories

- **A fake microphone, a real pipeline.** With a stand-in `arecord` producing a live-paced sine, the whole Linux microphone path ran: 256 windows in 16 seconds, rate check green, and after SIGINT or SIGTERM no capture process left behind. The stand-in is not a microphone. It does prove the plumbing.
- **Zero allocations, measured.** Processing a window takes about 18 microseconds on a 2.1 GHz virtual Xeon, with no allocations per window ([E-003](experiments/E-003-hot-path.md)). Tests keep it that way.
- **Nothing leaves but summaries, and a test says so.** The messages the engine publishes are flat objects of named numbers and short strings. A test fails if a field is added, so a waveform cannot sneak into a payload by accident ([ADR-0007](adr/0007-no-raw-signal-leaves-the-edge.md)).

---

## Still open

Listed here so nobody mistakes silence for success.

- **No real microphone yet.** The laptop test ([E-004](experiments/E-004-laptop-microphone.md)) is next. Expect surprises.
- **macOS and Windows capture** are tested as command lines only, never on those systems.
- **Firmware found, not yet run by us.** A comment in the serial reader used to point at firmware source that was not in this repository. The author's ESP32 sketch has since been added as `firmware/ADXL345/adxl345.ino`; `tests/lint/repo-checks.sh` compares its rate, baud and start marker with the engine. Its comments were left over from an 8000 Hz draft and the sketch has never been timed on a board by this project: whether it really streams 1600 Hz is for [E-006](experiments/E-006-vibration-bench.md) (and `avenge edge setup` measures it). An open question for that run: the I2C clock is not set in the sketch, and a register read at the default 100 kHz may take about as long as the 625 microsecond sample period.
- **No way to declare a new normal.** The baseline is frozen while the engine is in anomaly, so a lasting change (a fan, a TV) keeps it there until restart. Found in a simulation before any real room ([E-007](experiments/E-007-living-room-model.md)); what to do about it is not decided.
- **No Raspberry Pi numbers.** Nothing about the Pi is claimed until it is measured on one.
- **Broker outages** are designed for and not yet measured ([E-005](experiments/E-005-broker-outage.md)).
- **The end of a replay may depend on scheduling.** Found by reading the code while building the scorer, not measured: at the end of the input `edge-filter` stops the worker by cancelling it, while up to two windows of samples may still wait in its input channel, and the manager drops an event when its output buffer is full. A live sensor does not care; the claim that a recorded run replays to identical output ([E-004](experiments/E-004-laptop-microphone.md), step 8) does. The scorer does not use that path ([ADR-0011](adr/0011-score-the-detector-offline-against-labelled-segments.md)); `edge-filter` is unchanged until it is measured.
- **The detector misses slow faults and raises false alarms on steady vibration.** Measured on a model in [E-010](experiments/E-010-gradual-fault.md) (see "Twenty alarms an hour" above); not yet on a real sensor. The false-alarm pass line now exists ([E-011](experiments/E-011-false-alarms.md)): the vibration profile fails it at 17.5 per hour, all from the bands; the audio profile passes. Which setting makes them is measured ([E-012](experiments/E-012-false-alarm-causes.md)): the thresholds, but every setting of the present detector trades false alarms against detection, and none buys both. What to change in its structure is for an ADR judged by E-010, E-011 and E-012.
