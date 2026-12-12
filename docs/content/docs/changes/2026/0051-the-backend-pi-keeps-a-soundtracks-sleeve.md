---
title: "CHG-0051: The Backend Pi Keeps a Soundtrack's Sleeve"
weight: 51
---

# CHG-0051: The Backend Pi Keeps a Soundtrack's Sleeve

| | |
|---|---|
| **Date** | 2026-12-10 |
| **Change type** | Deployment |
| **Status** | {{< status-badge "in-progress" "In progress" >}} |
| **Systems** | The home backend Pi, `eds-backend` (`192.168.2.40`), on its card from before Deevnet ADR-0045: its services and the agent |
| **How** | `make -C deploy/backend push PI=192.168.2.40`, from the builder, first from `main` (`78d8ee1`), then from this record's branch (`dc1848a`), then from PR #132's (`c770070`) |
| **Risk** | Low. Most likely to go wrong: a record named wrongly, or no cover, which is what this fixes |
| **Decisions** | [ADR-0038](/docs/architecture/decisions/0038-the-turntable-names-the-original-album-by-what-is-on-it/) |
| **Related** | PR #130 (issues #125 to #128); [CHG-0044](/docs/changes/2026/0044-spotify-is-switched-from-the-backend-pis-console/), the push before from a branch; [CHG-0050](/docs/changes/2026/0050-the-backend-pi-gets-a-tenant2backend-card/), the card this Pi is not yet on |

---

## Summary

Side two of *Xanadu*, not in the owner's collection, was named as a
compilation, then as the single, and the stand went idle (#125 to #128).
After: the soundtrack is named for each of its artists, its sleeve is kept
through the side, and a cover that could not be fetched is asked for again
within a minute.

The first push broke the console for two minutes: `push.sh` gave it the
group and certificate paths of a tenant2backend card, which this Pi is not.
The push now does what the image does for an older card.

## Goal

- Every service active, at the version pushed.
- The console answering on 443.
- Side two of *Xanadu*: the soundtrack's sleeve on the stand from
  "I'm Alive" through "Xanadu" (ADR-0038's turntable check).

## Procedure

### Step 1: Push `main`

**Run:** `make -C deploy/backend push PI=192.168.2.40` from `78d8ee1`. The
builder had no host key for the Pi's new card; it was taken by IP, with the
owner's word that the card had been rebuilt.

**Verify:** each service active; `eds-backend-status`.

### Step 2: Push the fix to `push.sh`

**Run:** the same, from `dc1848a`.

**Verify:** the console active, with `SupplementaryGroups=deevnet-kit` and
`/etc/deevnet-kit/tls/` paths, and answering 200.

### Step 3: Play side two of *Xanadu*

**Verify:** the stand shows the soundtrack's sleeve through the side;
nowplayd names "Xanadu" for ELO's tracks and for the title song.

### Step 4: Push PR #132

Added after step 3 failed. MusicBrainz was searched once for each name of
the soundtrack, "Xanadu" and "Xanadu (From the Original Motion Picture
Soundtrack)", which are one search; only the second could name it, and on
the Pi the lookup ran out of its 10 s first.

**Run:** `make -C deploy/backend push PI=192.168.2.40` from `c770070`.

**Verify:** every service active; then step 3 again.

## Verification

Every check under Goal.

## Undo

`make -C deploy/backend push PI=192.168.2.40` from `8053922`, the merge
before PR #130.

## Outcome

| When (UTC) | Step | What happened |
|---|---|---|
| 2026-12-10 10:49 | 1 | `installed 78d8ee1`. palette, lightd, nowplayd and npagent active; the console failed with `216/GROUP`: its unit named the group `backend`, and this card's is `deevnet-kit` |
| 2026-12-10 10:50 | 1 | By hand, the two replacements the image makes for an older card; the console active at `78d8ee1`, answering 200. Down from 10:49:17 to 10:50:19 |
| 2026-12-10 10:50 | 1 | `eds-backend-status`: every check ok but iTunes, whose Mac was unreachable before the push too |
| 2026-12-10 10:52 | 2 | `installed dc1848a`; every service active; the console with the old group and paths, answering 200 |
| 2026-12-12 01:18 | 3 | "All Over the World", heard as from the soundtrack. Naming the original ran out of its 10 s (`context deadline exceeded`); the album as heard was taken, with iTunes' cover, 11 s after the track was heard |
| 2026-12-12 01:21 | 3 | Stopped: 20 s heard as silence from about 01:20:53. Not yet known whether the record was still playing (#129) |
| 2026-12-12 01:37 | 4 | `installed c770070`. The console failed again with `216/GROUP`: PR #132's branch was cut from `main`, without this record's fix to `push.sh`. Fixed by hand as at 10:50, active and answering 200 at 01:38:21 |

### Departures from the plan

- Pushed from the builder by IP, not from the owner's Mac by name:
  `eds-backend.local` does not resolve on the builder.
- The console's group, fixed by hand and then in `push.sh`; by hand again
  after step 4, pushed from a branch without that fix.
- Step 4, a fix found by step 3.

## Follow-ups

- [ ] Step 3 again, after step 4, the next time side two of *Xanadu* is
      played; then ADR-0038's check, and this record complete.
- [ ] Rebuild the backend image, so a new card has PRs #130 and #132 (CHG-0050's card
      will be built after it).
- [ ] #129: the driver leaves no trace when it hears music as silence.
