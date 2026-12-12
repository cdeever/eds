package turntable

import (
	"math"
	"testing"
	"time"
)

// listener is a follower with a trace beside it, as the driver runs them: it
// collects the lines the trace would log.
type listener struct {
	f     *follower
	tr    *trace
	notes []note
}

func newListener() *listener {
	return &listener{f: newFollower(20*time.Second, 20*time.Second, DefaultSilenceDB), tr: newTrace()}
}

// play hears so many blocks of a sound, every clip answered with a track.
func (l *listener) play(sound func() []int16, blocks int) {
	for range blocks {
		b := sound()
		level := Level(b)
		clip := l.f.hearAt(b, level)
		if clip != nil {
			l.f.answer(intro, nil)
		}
		if n := l.tr.block(level, level >= l.f.silence, l.f.hearing, clip != nil); n != nil {
			l.notes = append(l.notes, *n)
		}
	}
}

func (l *listener) keys() []string {
	var out []string
	for _, n := range l.notes {
		out = append(out, n.key)
	}
	return out
}

func (l *listener) want(t *testing.T, keys ...string) {
	t.Helper()
	got := l.keys()
	if len(got) != len(keys) {
		t.Fatalf("logged %v, want %v", got, keys)
	}
	for i := range keys {
		if got[i] != keys[i] {
			t.Fatalf("logged %v, want %v", got, keys)
		}
	}
}

// at is a sine whose level is about db dBFS.
func at(db float64) func() []int16 {
	amp := 32768 * math.Pow(10, db/20) * math.Sqrt2
	return func() []int16 {
		block := make([]int16, blockSamples)
		for i := range block {
			block[i] = int16(amp * math.Sin(float64(i)/8))
		}
		return block
	}
}

// pulses is sound that never stops long enough to be silence, and is never
// mostly music: one block loud in three.
func pulses() func() []int16 {
	n := 0
	return func() []int16 {
		n++
		if n%3 == 0 {
			return tone()
		}
		return hush()
	}
}

func TestTheNeedleComingDownIsSaid(t *testing.T) {
	l := newListener()
	l.play(tone, 3*60*second)

	l.want(t, noteHeard)
	if got, want := l.notes[0].levelDB, Level(tone()); math.Abs(got-want) > 0.1 {
		t.Fatalf("heard at %.1f dBFS, want %.1f", got, want)
	}
}

// A side heard as silence is what #129 could not tell afterwards: the idle
// line says how loud it was, a few dB under the threshold.
func TestMusicHeardAsSilenceLeavesItsLevel(t *testing.T) {
	l := newListener()
	l.play(at(-58), 5*60*second)

	l.want(t, noteIdle)
	if p := l.notes[0].peakDB; p < -59 || p > -57 {
		t.Fatalf("idle peak %.1f dBFS, want about -58", p)
	}
}

func TestAnIdleInputIsFarBelow(t *testing.T) {
	l := newListener()
	l.play(hush, 2*60*second)

	l.want(t, noteIdle)
	if p := l.notes[0].peakDB; p > -85 {
		t.Fatalf("idle peak %.1f dBFS, want far below the threshold", p)
	}
}

func TestSoundNeverSentIsSaidOnce(t *testing.T) {
	l := newListener()
	l.play(pulses(), 5*60*second)

	l.want(t, noteHeard, noteUnsent)
	n := l.notes[1]
	if n.musicShare < 0.3 || n.musicShare > 0.36 {
		t.Fatalf("music share %.2f, want about a third", n.musicShare)
	}
}

// A record played through sends a clip every twenty seconds: no unsent line.
// Stopping and starting again says each line again, once.
func TestEachStretchIsSaidOnce(t *testing.T) {
	l := newListener()
	l.play(tone, 2*60*second)
	l.play(hush, 3*60*second)
	l.play(tone, 2*60*second)
	l.play(hush, 3*60*second)

	l.want(t, noteHeard, noteIdle, noteHeard, noteIdle)
}
