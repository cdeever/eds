package turntable

import "github.com/cdeever/eds/services/nowplaying/internal/contract"

// channels watches the input's two channels for one that has gone silent
// while the other carries music (ADR-0048). The amplifier's tape output
// passes through an old selector whose contacts can drop a channel; the
// driver keeps following the record on the other, and says which is gone.
//
// Like the follower it has no clock but the audio: it counts blocks.
type channels struct {
	after   int     // blocks of one-sidedness, or of both, before the word changes
	silence float64 // dBFS

	word string // contract.ChannelNone, Left or Right
	said bool   // a silent channel has been logged, and its return is news

	leftGone  int // blocks in a row with the left silent and the right carrying music
	rightGone int // the same, the other way round
	both      int // blocks in a row with both carrying music

	// The last second of each channel's level, for the message.
	recentL, recentR []float64
}

func newChannels(after int, silenceDB float64) *channels {
	return &channels{after: after, silence: silenceDB, word: contract.ChannelNone}
}

// hear takes one block's level on each channel, and reports whether the word
// changed.
func (c *channels) hear(left, right float64) bool {
	c.recentL = lastSecond(c.recentL, left)
	c.recentR = lastSecond(c.recentR, right)

	l, r := left >= c.silence, right >= c.silence
	switch {
	case l && r:
		c.both++
		c.leftGone, c.rightGone = 0, 0
	case r:
		c.leftGone++
		c.rightGone, c.both = 0, 0
	case l:
		c.rightGone++
		c.leftGone, c.both = 0, 0
	default:
		// Neither carries music: between sides, or the needle lifted.
		// Nothing can be told about either, and the word stands.
		return false
	}

	word := c.word
	switch {
	case c.leftGone >= c.after:
		word = contract.ChannelLeft
	case c.rightGone >= c.after:
		word = contract.ChannelRight
	case c.both >= c.after:
		word = contract.ChannelNone
	}
	if word == c.word {
		return false
	}
	c.word = word
	return true
}

// levels are each channel's level over the last second, as the mean of its
// blocks' levels.
func (c *channels) levels() (left, right float64) {
	return mean(c.recentL), mean(c.recentR)
}

func lastSecond(recent []float64, level float64) []float64 {
	recent = append(recent, level)
	if len(recent) > 10 {
		recent = recent[len(recent)-10:]
	}
	return recent
}

func mean(levels []float64) float64 {
	if len(levels) == 0 {
		// The floor Level gives silence; not -Inf, which JSON cannot carry.
		return Level([]int16{0})
	}
	sum := 0.0
	for _, l := range levels {
		sum += l
	}
	return sum / float64(len(levels))
}
