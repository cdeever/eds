---
title: "ADR-0055: A Turntable On and Not Heard Is Said on the Console"
weight: 55
---

# ADR-0055: A Turntable Switched On and Not Heard for Two Minutes Is Said at the Top of the Console

| | |
|---|---|
| **Status** | {{< adr-status "Proposed" >}}, until the tape selector has dropped both channels once more and the console said so; see [What would settle it](#what-would-settle-it) |
| **Date** | 2026-12-11 |
| **Scope** | What the console says when a source's equipment is switched on and nothing has been heard from it for a while, and where on the page. Not how the driver hears silence, which is [ADR-0026](/docs/architecture/decisions/0026-what-silence-means-on-the-turntable/)'s and [ADR-0048](/docs/architecture/decisions/0048-the-turntable-is-heard-on-both-channels/)'s. |
| **Extends** | [ADR-0048](/docs/architecture/decisions/0048-the-turntable-is-heard-on-both-channels/), which says when one channel is silent and cannot say when both are; [ADR-0023](/docs/architecture/decisions/0023-a-source-that-is-switched-on-holds-the-stand/), whose beacon says the turntable is on |
| **Related** | [ADR-0018](/docs/architecture/decisions/0018-a-console-of-eds-own/), the console that only looks; [ADR-0034](/docs/architecture/decisions/0034-presence-is-heard-not-remembered/), presence; issue #129; [CHG-0051](/docs/changes/2026/0051-the-backend-pi-keeps-a-soundtracks-sleeve/) |

---

## Context

**On the evening of 2026-12-11 a record played in the room for twenty
minutes and EdS heard nothing.** Side one of *Xanadu* was on the turntable,
the turntable's beacon said it was on, and the driver said `stopped`. A
recording of the input read -77 dBFS, the floor of the sound card. The
Onkyo's tape selector, worked back and forth, brought the sound back. A
fix to nowplayd had been pushed in the meantime on the belief that the
naming was at fault.

**It was the second time.** On 2026-12-10 the first two tracks of side two
were missed the same way, and nothing in the log said why (#129). On
2026-10-25 the same selector dropped one channel (ADR-0048).

**A dropped channel can be told; two cannot.** With one channel silent the
other is the proof that a record is playing. With both silent, the input is
what an input with no record on sounds like: the needle up, the turntable
on and the record still in its sleeve. The driver, listening, cannot tell
the two apart, and does not know whether the turntable is on.

**The console knows both.** It hears the turntable's beacon, which is on
only while the turntable is switched on (ADR-0023), and the turntable's
state, which says whether anything is being heard.

## Options considered

**In the driver.** A third word on ADR-0048's `input` topic, `both`, after
some minutes of silence. The driver does not know the turntable is on, and
would say `both` every evening the turntable is off and the Pi is not.

**In nowplayd.** It too hears the beacon and the state. A warning there is a
log line and a new topic for the console to read, and one more grant, to say
what the console can already see.

**In the console, from what it already hears.** No new topic, no grant, no
change to the driver or nowplayd. It is a page, and nobody is told who is not
looking at it. But the console is where the owner looks when the stand
seems wrong, and a phone being told about a tape selector is more than the
fault deserves, as ADR-0048 said of one channel.

**In the page alone**, as its note that Spotify's driver has not come online
is. That timer starts when the page is opened, so a page opened ten minutes
into the fault would wait two more minutes to say so.

## Decision

**The console says, at the top of its page, when a source's equipment has
been switched on for two minutes and nothing has been heard from it since,
and what to do.**

- **Worked out in the console's view**, which hears every message as it
  comes, and not in the page: a page opened in the middle of the fault shows
  it at once.
- **A beacon speaks for the source its name begins with**:
  `turntable-power-01` for `turntable`, as the page already names it.
- **Nothing heard** is: the beacon online, the source's driver online, the
  source not `playing`, and two minutes (`NothingHeardAfter`) since the
  later of the beacon coming on and the source last playing. Two minutes is
  longer than a record takes to turn over with the twenty seconds before the
  driver says `stopped`, and short enough to be seen before a side is lost.
- **A driver that is down is left out**: the page already shows it down.
- **The snapshot carries it** as `nothing_heard`, a list of the source, the
  beacon and when the silence began. The view's ticker notices the two
  minutes passing, since no message marks them.
- **The page shows it in a bar under the header**, in the accent color:
  "The turntable is on and nothing has been heard since 8:37 PM. If a record
  is playing, the sound is not reaching EdS: work the amplifier's tape
  selector back and forth, and set it back." It goes when music is heard or
  the turntable is switched off.
- **The console still only looks** (ADR-0018). It publishes nothing for it
  and is granted nothing more.

## Consequences

- **The two faults of the tape selector are both said, each where it
  belongs**: one channel by the driver, on the "Song detector" pill
  (ADR-0048); both by the console, at the top of the page.
- **A turntable left on with no record is said too**, after two minutes.
  The wording says "if a record is playing", and the bar is gone the moment
  one is.
- **Nothing reaches the log store.** The console logs nothing for it; the
  driver's `stopped` is all the log says, as before. #129's other half, a
  line in the agent's log when music is first heard after silence, is not
  done here.
- **Any source with a beacon gets it.** Only the turntable has one.

## What would settle it

- [ ] The view's tests: two minutes after the beacon comes on with nothing
  played; gone when music is heard; two minutes again after a side ends; not
  while the turntable is off; not while the driver is down.
- [ ] On the backend Pi, the turntable switched on with no record: the bar
  under the header two minutes later, gone when a record is put on.
- [ ] The tape selector dropping both channels in earnest, and the bar
  saying so before a side is over.
