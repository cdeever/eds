package turntable

import "math"

// trace leaves a mark of what the driver heard where it would otherwise say
// nothing (#129). A side once went unreported for fourteen minutes with not a
// line in the log: whether the input was too quiet, or music was heard and
// never sent, could not be told afterwards. Three lines tell them apart:
//
//   - heard: the first music after silence, and how loud it was.
//   - idle: a minute into silence, the loudest it got. Music heard as
//     silence shows here as a peak just under the threshold; an input with
//     nothing on it, far below.
//   - unsent: a minute of listening with no clip sent, with the level and
//     how much of it was loud enough to be music.
//
// Each is said once a stretch. Like the follower it has no clock but the
// audio: it counts blocks.
type trace struct {
	minute  int // blocks in a minute
	hearing bool

	idle     int // blocks of this stretch of silence
	idlePeak float64
	idleSum  float64

	unsent      int // blocks heard since a clip was last sent
	unsentSum   float64
	unsentMusic int
}

// note is one line for the log.
type note struct {
	key        string
	levelDB    float64 // heard: the block's level
	peakDB     float64 // idle: the loudest block of the minute
	meanDB     float64 // idle, unsent: the minute's mean level
	musicShare float64 // unsent: the share of the minute heard as music, 0 to 1
}

const (
	noteHeard  = "turntable.heard"
	noteIdle   = "turntable.idle"
	noteUnsent = "turntable.unsent"
)

func newTrace() *trace {
	return &trace{minute: 60 * 10, idlePeak: math.Inf(-1)}
}

// block takes one block: its level, whether it was loud enough to be music,
// whether the follower is hearing a record after it, and whether a clip was
// sent on it. It returns a line to log, or nil.
func (t *trace) block(level float64, music, hearing, sent bool) *note {
	was := t.hearing
	t.hearing = hearing

	if !hearing {
		if was {
			t.idle, t.idlePeak, t.idleSum = 0, math.Inf(-1), 0
		}
		if t.idle > t.minute {
			return nil // said for this stretch
		}
		t.idle++
		t.idleSum += level
		t.idlePeak = math.Max(t.idlePeak, level)
		if t.idle == t.minute {
			return &note{key: noteIdle, peakDB: t.idlePeak, meanDB: t.idleSum / float64(t.minute)}
		}
		return nil
	}

	if !was {
		t.idle = 0
		t.resetUnsent()
		if music {
			return &note{key: noteHeard, levelDB: level}
		}
	}
	if sent {
		t.resetUnsent()
		return nil
	}
	if t.unsent > t.minute {
		return nil // said for this stretch
	}
	t.unsent++
	t.unsentSum += level
	if music {
		t.unsentMusic++
	}
	if t.unsent == t.minute {
		return &note{key: noteUnsent, meanDB: t.unsentSum / float64(t.minute),
			musicShare: float64(t.unsentMusic) / float64(t.minute)}
	}
	return nil
}

func (t *trace) resetUnsent() {
	t.unsent, t.unsentSum, t.unsentMusic = 0, 0, 0
}
