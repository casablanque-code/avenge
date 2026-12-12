# Experiments

One file per experiment. A result without its setup is a rumour, so every file says what was run, on what, with which commands, what came out, and what the result does **not** show.

## Rules

1. **Decide the pass line before you look at the data.** Write it in the file first.
2. **One experiment, one file.** Runs are added to the file; old runs stay.
3. **Failed and inconclusive runs stay.** Delete nothing that disagreed with us.
4. **Say where it ran.** Machine, OS, Go version, source revision. A number from one machine is a number about that machine.
5. **Keep synthetic (`S`) and hardware (`B`) separate.** Evidence levels are defined in [RESEARCH.md](../RESEARCH.md#evidence-levels).
6. **Every number has a command.** If it cannot be regenerated, it does not go in.

Start from the [template](TEMPLATE.md).

## Recording the environment

Every experiment file starts from the output of the engine itself:

```
./edge/edge-filter --report        # paste the result into the experiment file
```

It gives the build (version, commit, whether the tree was modified), platform, time, input and the resolved configuration, and nothing secret. It cannot know the hardware, so add by hand the CPU and the microphone or sensor:

| | Linux | Windows (PowerShell) |
|---|---|---|
| CPU | `lscpu \| grep 'Model name'` | `(Get-CimInstance Win32_Processor).Name` |
| OS | `lsb_release -d` | `(Get-CimInstance Win32_OperatingSystem).Caption` |
| Audio devices | `edge-filter --list-audio` | `edge-filter.exe --list-audio` |
| Checksum of a recording | `sha256sum room.pcm` | `Get-FileHash room.pcm` |

## Keeping the input

Anything that depends on a recording: save it with `--record`, write its SHA-256 and its length in the experiment file, and keep the file outside the repository (it may contain private sound). A result that cannot be replayed from its recording is a result nobody can check, including us in six months. See [Recording and replaying a run](../OPERATIONS.md#recording-and-replaying-a-run).

## Scoring a run against known truth

When somebody else has said which stretches of a recording are normal and which are not (a public dataset, or a stream we built from labelled clips), the numbers come from `avenge-eval`, not from reading the console ([ADR-0011](../adr/0011-score-the-detector-offline-against-labelled-segments.md)):

```
cd edge && go build -o avenge-eval ./cmd/avenge-eval && cd ..
./edge/avenge-eval --segments --json run1.json stream.json > run1.md
```

The manifest (`stream.json`) sits next to the stream and names it:

```json
{
  "stream": "fan-id00.pcm",
  "format": "pcm_s16le",
  "sample_rate": 16000,
  "stream_sha256": "<64 hex characters, optional, checked>",
  "profile": "audio",
  "segments": [
    {"name": "normal/00000000.wav", "label": "normal", "start": 0, "end": 160000},
    {"name": "abnormal/00000003.wav", "label": "abnormal", "start": 160000, "end": 320000}
  ]
}
```

`format` is `pcm_s16le` or `jsonl`; `start` and `end` count samples (end exclusive); segments are sorted and do not overlap, and a gap between them is not scored. `--profile` overrides the manifest's profile. The tool never reads `.env`.

The rules, fixed before any dataset was scored:

- A window belongs to the segment that holds its **last** sample: the engine decides when that sample arrives.
- The first windows, which the engine learns as normal, are not scored, and every sample of them must lie in a `normal` segment. Otherwise the run is refused: a baseline learned on abnormal data makes every later number meaningless.
- An **onset** is a window in anomaly after one that was not. On a normal segment it is a false alarm; an abnormal segment "with an onset inside" is a detection.
- An onset on a window that starts in the previous segment is counted **on a join** as well: the joins of a constructed stream are discontinuities a real machine does not have. With clips that are not a whole number of windows long (10 s at 16 kHz is 156.25 windows of 1,024), a fault that is noticed at once also lands on a join, so the column is read together with the latency.
- A segment **entered already in anomaly** carries the state of the segment before it: it can be in anomaly without an onset of its own. Both counts are reported, because a frozen baseline makes this common.
- **Latency** runs from the start of the segment to the end of the window that reported the onset. It measures from the start of the clip, not from the start of the fault inside it, which a per-clip label does not give.

The tool counts; it has no pass line. The pass line stays in the experiment file, written before the data. The report carries the build, the checksums of the manifest and the stream and the resolved configuration; paste it into the experiment file, keep the JSON next to it.

## Index

| ID | Question | Level | Status |
|---|---|---|---|
| [E-001](E-001-data-reduction.md) | How much smaller is what we send than what we read? | S, later B | planned |
| [E-002](E-002-tone-sweep.md) | How faint a tone does the detector notice, over which noise? | S | run 1 done |
| [E-003](E-003-hot-path.md) | What does a window cost, and does it allocate? | S | run 1 done (one machine) |
| [E-004](E-004-laptop-microphone.md) | What does the audio profile do in a real room? | B | planned, next |
| [E-005](E-005-broker-outage.md) | What survives when the broker goes away? | S | planned |
| [E-006](E-006-vibration-bench.md) | Does the vibration path work on a real sensor? | B | planned |
| [E-007](E-007-living-room-model.md) | What happens with a TV, speech, a sound that stays on? | S (crude model) | run 1 done, exploratory |
| [E-008](E-008-storage-growth.md) | Does the disk stay bounded in a long run? | S | planned |
| [E-009](E-009-public-datasets.md) | Does it find real faults in public recordings, and how often does it cry wolf? | P | planned |
| [E-010](E-010-gradual-fault.md) | Does it notice a fault that grows slowly, with gravity on the axis? | S | run 2 done: H10 supported on the model (ADR-0012) |
| [E-011](E-011-false-alarms.md) | How often does it cry wolf on a machine with nothing wrong? | S | run 2 done: H11 supported on the models (ADR-0012) |
| [E-012](E-012-false-alarm-causes.md) | Which setting makes the vibration profile cry wolf, and what does changing it cost? | S | run 1 done: thresholds, at the cost of detection; no setting buys both |
| [E-013](E-013-spread-learns-drift.md) | Is a slow fault absorbed by the spread or by the mean? | S | run 1 done: by the mean |
| [E-014](E-014-detector-candidates.md) | Which ADR-0012 candidate passes E-010 and E-011 at once? | S | run 2 done: K5 qualifies, now the default |
