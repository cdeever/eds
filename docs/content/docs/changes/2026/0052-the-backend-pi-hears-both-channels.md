---
title: "CHG-0052: The Backend Pi Hears Both Channels"
weight: 52
---

# CHG-0052: The Backend Pi Hears Both Channels, and Lists a Soundtrack by MusicBrainz

| | |
|---|---|
| **Date** | 2026-12-12 |
| **Change type** | Deployment |
| **Status** | {{< status-badge "in-progress" "In progress" >}} |
| **Systems** | The home backend Pi, `eds-backend` (`192.168.2.40`), on its card from before Deevnet ADR-0045: its services, the agent, and the broker accounts `eds-console` and `eds-np-relay` |
| **How** | `make -C deploy/backend push PI=192.168.2.40`, from the builder, from PR #134's branch (`54ec52b`) on `main` with PR #133 |
| **Risk** | Low. Most likely to go wrong: the capture in stereo not what the card gives, and the stand stopped; undone by pushing `5c53733` |
| **Decisions** | [ADR-0048](/docs/architecture/decisions/0048-the-turntable-is-heard-on-both-channels/), [ADR-0055](/docs/architecture/decisions/0055-a-turntable-on-and-not-heard-is-said-at-the-top-of-the-console/), [ADR-0038](/docs/architecture/decisions/0038-the-turntable-names-the-original-album-by-what-is-on-it/) |
| **Related** | [CHG-0051](/docs/changes/2026/0051-the-backend-pi-keeps-a-soundtracks-sleeve/), the push before; issue #129 |

---

## Summary

Before: the driver heard the left channel alone, a tape selector that
dropped both channels was said nowhere, and side two of *Xanadu* lost its
sleeve on two tracks of five. After: both channels are heard and the louder
decides; one dropped is said on the console's "Song detector" pill, both
dropped at the top of the console; a record Deezer cannot find is listed by
MusicBrainz, and a film's song is named on its soundtrack.

The tenant's Terraform, which grants the same topic there, is not applied:
that needs dvntm.

## Goal

- Every service active at `54ec52b`; the console on this card's group.
- `arecord -c 2`, and the record followed through the restart.
- `eds-console` and `eds-np-relay` granted `nowplaying/source/+/input` and
  `nowplaying/source/turntable/input`; the console showing the word.
- Side one and side two of *Xanadu* under the soundtrack's sleeve.

## Procedure

### Step 1: Push

**Run:** `make -C deploy/backend push PI=192.168.2.40` from `54ec52b`, with
side one playing.

**Verify:** each service active; `arecord -c 2`; `eds-backend-setup`
granting both accounts; the console's `api/state` with the turntable's
`input`.

### Step 2: A side of *Xanadu*

**Verify:** each track named as the soundtrack, the sleeve kept.

### Step 3: The tape selector

**Verify:** the turntable on with no record: the bar at the top of the
console after two minutes, gone when a record is put on. One side of the
tape output unplugged: the pill amber with the channel named, and one
`turntable.channel_silent` in the log.

## Verification

Every check under Goal, and the checks of ADR-0048 and ADR-0055.

## Undo

`make -C deploy/backend push PI=192.168.2.40` from `5c53733`, the merge
before PR #133. The grants can stay: nothing else publishes there.

## Outcome

| When (UTC) | Step | What happened |
|---|---|---|
| 2026-12-12 02:18 | 1 | `installed 54ec52b`; both accounts granted; every service active; the console with `deevnet-kit` (CHG-0051's fix to `push.sh`), answering 200; `arecord ... -c 2` |
| 2026-12-12 02:20 | 1 | "Dancin'", playing through the push, heard again at 02:20:13, 18 s after the agent restarted, and named the soundtrack with iTunes' cover. The console's state: the turntable `online`, `input` `none`; nothing in `nothing_heard` |

### Departures from the plan

- Pushed from PR #134's branch before it was merged, as CHG-0044 was.

## Follow-ups

- [ ] Steps 2 and 3, and this record complete.
- [ ] The tenant's Terraform applied, on a day on dvntm.
- [ ] Rebuild the backend image, so a new card has PRs #130 to #134.
- [ ] #129's other half: a line in the agent's log when music is first heard
      after silence, with its level.
