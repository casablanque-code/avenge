# ADR-0011: Score the detector offline, against labelled segments

**Status:** accepted. Implemented as `avenge-eval` and `edge/internal/evaluate`; tested on synthetic clips. Not yet run on a public dataset ([E-009](../experiments/E-009-public-datasets.md) is the first).

## Context

Every claim about detection so far came from a test harness written for one experiment (E-002, E-007) or from reading the console. The next experiments (E-009 on public recordings, then every change to the detector) need the same question answered many times: on this stream, whose truth somebody else wrote down, how many false onsets, how many faults found, how late. Answering it by hand from console output invites exactly the mistakes in [LAB-NOTES](../LAB-NOTES.md): a count named after something it does not count, a rule decided after looking at the result.

Reading the engine's replay path for this showed two more reasons not to score from `edge-filter` output. The manager hands events over a buffered channel and drops them when it is full, and at the end of the input it stops the worker by cancelling it while up to two windows of samples may still wait in its input channel. Neither matters for a live sensor. Both make the end of a replay, and the event list of a long replay, depend on scheduling. Not measured yet; see [LAB-NOTES](../LAB-NOTES.md#still-open).

## Options considered

1. **Parse the console output of `edge-filter --input`.** No new code in the engine, but the score would rest on a human-readable format and on the channel path above.
2. **Score inside per-experiment Go tests**, as E-002 and E-007 do. Fine for synthetic signals that a test generates; a recording of a public dataset cannot live in the repository, so the test cannot carry it.
3. **A separate command that runs the engine's per-sensor pipeline synchronously** on a stream named by a manifest, and scores it with fixed, written rules.

## Decision

Option 3.

- **Same pipeline, no channels.** `sensor.NewOfflineWorker` returns the `SensorWorker` that the manager runs; the evaluator calls `Ingest` sample by sample from one goroutine. Every complete window is processed and every event is seen. The evaluator cross-checks its window and anomaly counts with the worker's own counters and refuses to report if they differ.
- **Truth is a manifest**, a JSON file next to the stream: format, sample rate, optional SHA-256 of the stream (checked), and sorted segments in samples, each `normal` or `abnormal`. Truth per segment, because public datasets label clips, not milliseconds.
- **The rules are fixed and written down** ([experiments/README.md](../experiments/README.md#scoring-a-run-against-known-truth)): a window belongs to the segment of its last sample; onsets on a window that straddles a join are counted apart; latency runs to the end of the deciding window.
- **A baseline learned on abnormal data is refused,** not scored: the learning period must lie wholly in normal segments.
- **No `.env`, no MQTT.** Profile from the manifest or `--profile`, sample rate and format from the manifest. The report names the build, the checksums of manifest and stream and the resolved configuration.
- **Neutral.** The tool counts; it has no pass line. Pass lines stay in the experiment files, written before the data.

## Trade-offs

A third command to maintain. It is not in the release archives: it is a research tool, built from source. The evaluator does not exercise the live path (channels, `Send` dropping samples, MQTT); that path has its own tests and E-005. Per-segment truth cannot say whether an onset came at the right moment inside a clip, only in which clip.

## How to test it

Unit tests with hand-made traces pin every rule (attribution, joins, carried-over anomaly, latency, refusals). A synthetic run through the real pipeline must find the tone clips and raise no false onsets in a quiet room, and two runs on the same stream must give identical results. A stream built from simulator clips gives the same numbers from the built binary on every run.

## Revisit when

A dataset needs truth finer than a segment (onset times inside a clip), or the live path starts to differ from the offline one in a way that matters for a result (then the evaluator must drive the manager, or the difference must be measured).
