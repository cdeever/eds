---
title: "CHG-0053: voiced Takes Songs, Artists and Albums Alone"
weight: 53
---

# CHG-0053: voiced Takes Songs, Artists and Albums Alone

| | |
|---|---|
| **Date** | 2026-12-13 |
| **Change type** | Deployment |
| **Status** | {{< status-badge "in-progress" "In progress" >}} |
| **Systems** | voiced, nowplayd and the console on the services workload; eds-inventory beside them; the iTunes driver on the relay Pi (`dv02rpi002p01`) |
| **How** | `make -C deploy deploy WHERE=builder` and `make -C deploy units` from main; eds-inventory's own `deploy/`; `make -C deploy/relay push` |
| **Risk** | Low. Each service keeps its last image until the new one starts. Most likely to go wrong: the relay Pi is not reachable, and a song or an artist asked for reaches an iTunes driver that does not know the command, which fails it and leaves the music as it was |
| **Decisions** | [ADR-0056](/docs/architecture/decisions/0056-a-request-can-name-a-song-an-artist-or-an-album-alone/) |
| **Related** | [CHG-0049](/docs/changes/2026/0049-the-ears-wake-to-hey-dj-ed/), whose voiced this replaces; eds #122 and #138, eds-inventory #12 |

---

## Summary

ADR-0056 lets a request name a song by its artist, an artist to shuffle, or
an album without its artist, adds more wordings for an album, and puts "How
to ask" on the console. Its code was written on 2026-11-11 as eds #122,
which merged into `wakeword-training` after that branch had already reached
main, so it reached main only on 2026-12-13, as #138, with its decision
renumbered from 0055 to 0056. eds-inventory #12 (`GET /v1/albums/find`)
merged the same day.

The workload already ran most of it: voiced at `7b102cf`, the console at
`e64b6ca` and eds-inventory at `4bb498b` were deployed from the branch on
2026-11-11 at 17:19 UTC, with no record. This change brings the workload to
main, records what runs, and puts the iTunes driver's half on the relay Pi,
which no deploy has done yet.

Deploying main also carries what merged since the workload's last deploy:
nowplayd's soundtrack and MusicBrainz work (#125–#128, #130–#134), the
turntable's trace (#136), and the console's bar for a turntable on and not
heard (ADR-0055, #133).

## Goal

- [x] voiced, nowplayd and the console on the workload log a version built
      from main at or after `698edb7`; eds-inventory from main at or after
      #12's merge.
- [x] The relay Pi's `eds-agent-status` names a build at or after `698edb7`.
- [ ] The console's "How to ask" opens from its header.
- [ ] Spoken, each plays: "Play Come Together by the Beatles", "Play some
      Van Halen", and "Play Abbey Road" (ADR-0056's "What would settle it").
      The artist and the album played on 2026-12-13; the song did not yet.

## Scope

**In scope:** voiced, nowplayd, the console and eds-inventory on the
workload; npagent on the relay Pi.
**Out of scope:** the backend Pi (CHG-0050 to CHG-0052); the ears'
firmware; the tenant's Terraform, whose grants of `nowplaying/source/+/input`
(ADR-0048) are not applied yet. Until they are, the workload's console does
not hear which channel of the turntable went quiet; nothing else changes.

## Risk and impact

| Risk | Where | Guard |
|---|---|---|
| The relay Pi is unreachable | the relay Pi | Workload first; the relay waits. A `play_track` or `play_artist` to the old driver fails as an unknown command and the music stays as it was |
| A soundtrack change named for the backend Pi misbehaves on the workload | nowplayd | The same code runs on the backend Pi (CHG-0051, CHG-0052); undo below |
| The console subscribes to a topic it is not granted | the broker | Refused silently; the bar for a dead channel waits for the grant |

## Procedure

### Step 1: The workload, from main

```bash
make -C deploy deploy WHERE=builder
make -C deploy units
```

### Step 2: eds-inventory, from its main

By its own `deploy/` in `../eds-inventory`.

### Step 3: The relay Pi

```bash
make -C deploy/relay push
make -C deploy/relay status
```

## Verification

The Goal's checks, the spoken ones with iTunes reachable from the relay Pi.

## Undo

Deploy the earlier commit the same way: `7b102cf` for voiced, nowplayd and
the console (the branch's, as ran from 2026-11-11), `4bb498b` for
eds-inventory; `make -C deploy/relay push` from the relay's previous build.

## Outcome

| When (UTC) | Step | What happened |
|---|---|---|
| 2026-11-11 17:19 | — | Found on 2026-12-13: voiced `7b102cf`, the console `e64b6ca` and eds-inventory `4bb498b` deployed from the unmerged branch, with no record. Last restarted 2026-12-11 13:58. |
| 2026-12-13 | 3 | Checked first: builder could not reach the relay Pi (SSH timed out). builder also had no host key for the workload; the Mac's, ED25519 `SHA256:6EIeLiu…Jhk`, matched what it was offered and was added to builder's `known_hosts`. |
| 2026-12-13 14:12 | 1 | Stopped at once: builder (`dv00bld001p01`) has no `/srv/eds-deploy-build`, and `cdeever` cannot make one there. |
| 2026-12-13 14:14 | 1 | Again with `BUILD_DIR=/home/cdeever/eds-deploy-build`: nowplayd, voiced and the console sent (4 MB each); palette, lightd, scribe-base and scribe unchanged and not sent. `units` from `~/eds/deploy`; all seven units active. voiced and the console log `version=698edb7`, no warnings; the console serves "How to ask" with its 20 examples. |
| 2026-12-13 14:15 | 2 | eds-inventory from a worktree of its main, `bccaa28` (#12 and its renumbered comments): 11 MB sent, active, `version=bccaa28`. On the workload, `/v1/albums/find?title=Abbey Road` answers The Beatles alone, and "The Wall" Pink Floyd alone. |
| 2026-12-13 14:16 | 3 | Waits: the relay Pi answers neither SSH nor ping from builder, and the tenant's console hears no source. Until it is pushed, a song or an artist asked for by voice fails at the old iTunes driver; an album plays as before. |
| 2026-12-13 14:17 | 3 | The owner plugged the relay Pi in. `make -C deploy/relay push`: "installed 698edb7; npagent is active". It booted on its last saved time, 2026-12-07 12:14 (no clock of its own), and NTP set it at 14:17:48, as the push landed; tar's "in the future" warnings are that. `eds-agent-status`: broker, Spotify and the second leg ok; iTunes paired, but `192.168.2.104:3689` not reachable, so its driver is offline; no `plughw:CODEC`, the turntable's card being on the backend Pi. |
| 2026-12-13 14:20–14:21 | Verification | iTunes up; the owner spoke four requests to `respeaker-01`, each written and read in under a second, with `duck` and `unduck` around each. **"Play some Van Halen"**: `play_artist`, 73 songs; "And the Cradle Will Rock..." at 14:20:29. **"Play Abbey Road"**: the inventory named The Beatles alone; `play_album`; "Come Together" [Abbey Road] at 14:20:42. **"Play Come Together by the Beatles"** at 14:20:12, with iTunes stopped since nowplayd's idle at 14:18:39: `play_track` failed, "playing "" by """ after the 1.5 s check. Said again at 14:21:08 during *Abbey Road*: succeeded on the first poll, which proves nothing, since "Come Together" was already playing; nothing stopped after it, as a missed query would have. Open: whether iTunes for Windows takes `daap.itemname`, or is slower than 1.5 s from stopped. |
| 2026-12-13 14:26 | Verification | After AWOLNATION was started at the PC (14:24:12, not by voiced), both woke and were understood, and both failed at the driver. **"Come Together by the Beatles"**: the paused AWOLNATION song stayed; nothing changed and nothing stopped. **"Some Van Halen"**: the artist's cue at place 22 played "Sunday Morning" by the Velvet Underground; the driver took it for a place past the end, tried place 4, and ran out of time (`context deadline exceeded`), the Velvet Underground left playing. The same artist's cue worked at 14:20, from a freshly started, stopped iTunes. Not looked into further today, at the owner's word. |

### Departures from the plan

- The workload's images were built in builder's home, not `/srv/eds-deploy-build`, which builder no longer has. `BUILD_DIR` is the Makefile's to override; its default is unchanged.

## Follow-ups

- [ ] The tenant's grants of `nowplaying/source/+/input` (console) and
      `nowplaying/source/turntable/input` (np-relay): `make plan`, applied by
      the owner.
- [ ] builder's `/srv/eds-deploy-build`, made by its owner, or the
      Makefile's default moved under the login's home as eds-inventory's is.
- [ ] The spoken checks, with iTunes reachable from the relay Pi.
- [ ] `play_track` has never played a song it was not already on: find
      whether iTunes for Windows takes `daap.itemname` in a cue query at all
      (ADR-0056's open question), by asking it directly from the relay Pi.
- [ ] `play_artist` played another artist once iTunes had been played from
      the PC: whether a remote's cue query goes to the list iTunes was last
      played from, not the library. If so, the driver should not read a
      place it cannot check as "past the end".
- [ ] The ears say "voiced asked for an album" for a song and an artist too;
      their firmware predates ADR-0056.
