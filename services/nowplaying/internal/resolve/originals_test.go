package resolve

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// The catalogs as they answered on 2026-10-19, cut down to what the tests need.
type catalogs struct {
	t        *testing.T
	mu       sync.Mutex
	asked    []string
	mbBroken bool
	// mbOnce: MusicBrainz answers once, and is then too busy, as it was
	// for the Pi on 2026-12-12.
	mbOnce bool
	mbSeen int
}

func (c *catalogs) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	c.asked = append(c.asked, r.URL.Path+"?"+r.URL.RawQuery)
	broken := c.mbBroken
	if strings.HasPrefix(r.URL.Path, "/ws/2/") {
		c.mbSeen++
		broken = broken || (c.mbOnce && c.mbSeen > 1)
	}
	c.mu.Unlock()
	q := r.URL.Query().Get("q")
	reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	type artist struct {
		Name string `json:"name"`
	}
	type album struct {
		ID    int64  `json:"id,omitempty"`
		Title string `json:"title"`
	}
	type track struct {
		Title  string `json:"title"`
		Artist artist `json:"artist"`
		Album  album  `json:"album"`
	}
	pf := artist{"Pink Floyd"}
	journey := artist{"Journey"}
	elo := artist{"Electric Light Orchestra"}
	onj := artist{"Olivia Newton-John"}
	switch {
	case r.URL.Path == "/search/track":
		var data []track
		switch q {
		case "Pink Floyd Pigs On the Wing, Pt. 1":
			// As on 2026-10-19: nothing, for the title as the recognizer
			// writes it.
		case "Pink Floyd pigs on the wing 1":
			data = []track{
				{"Pigs on the Wing 1", pf, album{Title: "Animals"}},
				{"Pigs on the Wing 2", pf, album{Title: "Animals"}},
				{"Pigs on the Wing (8-Track Version)", pf, album{Title: "8-Tracks"}},
				{"Pigs on the Wing 1 (2018 Remix)", pf, album{Title: "Animals (2018 Remix)"}},
			}
		case "Olivia Newton-John Magic (Remastered 2022)", "Olivia Newton-John magic":
			// As on 2026-12-12: her best-of, remastered, and live albums;
			// not the soundtrack.
			data = []track{
				{"Magic (Remastered 2022)", onj, album{Title: "Olivia's Greatest Hits (Vol. 2 / Deluxe Edition / Remastered)"}},
				{"Magic (Live)", onj, album{Title: "Olivia's Live Hits"}},
				{"Making A Good Thing Better", onj, album{Title: "Making A Good Thing Better"}},
			}
		case "Pink Floyd Dogs":
			data = []track{
				{"Dogs", pf, album{Title: "Animals"}},
				{"Dogs (2018 Remix)", pf, album{Title: "Animals (2018 Remix)"}},
			}
		case "Pink Floyd Time":
			data = []track{
				{"Time", pf, album{Title: "The Dark Side of the Moon"}},
				{"Time (Live)", pf, album{Title: "Pulse (Live)"}},
				{"Time", pf, album{Title: "A Foot in the Door: The Best of Pink Floyd"}},
			}
		case "Pink Floyd Speak to Me/Breathe":
			data = []track{
				// Tributes by artists whose names contain the band's.
				{"Speak To Me / Breathe In The Air", artist{"The Machine Performs Pink Floyd"}, album{Title: "Symphonic Side Of The Moon"}},
				{"Speak to Me / Breathe", artist{"The Pink Floyd Story"}, album{Title: "The Great Gig in the Sky"}},
				// A single named after a track, listed first.
				{"The Great Gig in the Sky", pf, album{Title: "The Great Gig in the Sky"}},
				{"Speak to Me", pf, album{Title: "The Great Gig in the Sky"}},
				{"Speak to Me", pf, album{Title: "The Dark Side Of The Moon (50th Anniversary) [2023 Remaster]"}},
				{"Speak to Me", pf, album{Title: "The Dark Side of the Moon"}},
			}
		case "Journey Wheel In the Sky":
			// As on 2026-10-29: live albums, a best-of, and the 2008
			// re-recording, and never Infinity, the record it is from.
			data = []track{
				{"Wheel in the Sky (2024 Remaster)", journey, album{Title: "Greatest Hits (2024 Remaster)"}},
				{"Wheel in the Sky", journey, album{Title: "Revelation"}},
				{"Wheel in the Sky (Live at Cobo Hall in Detroit, Michigan, August 1980)", journey, album{Title: "Captured"}},
				{"Wheel in the Sky", journey, album{Title: "Alive in America"}},
			}
		case "Pink Floyd See Emily Play":
			data = []track{{"See Emily Play", pf, album{Title: "Relics"}}}
		case "Electric Light Orchestra All Over the World":
			// As on 2026-12-10: the soundtrack, filed as "Xanadu" under
			// Various Artists, and a budget compilation MusicBrainz does not
			// know, which the backend Pi was given.
			data = []track{
				{"All Over The World", elo, album{ID: 248397, Title: "Xanadu"}},
				{"All Over the World", elo, album{ID: 900088, Title: "Zoom Platinum Artists - Volume 88"}},
				{"Ma-Ma-Ma Belle", elo, album{Title: "All Over The World: The Very Best Of ELO"}},
			}
		}
		reply(map[string]any{"data": data})
	case r.URL.Path == "/search/album":
		type hit struct {
			ID     int64  `json:"id"`
			Title  string `json:"title"`
			Artist artist `json:"artist"`
		}
		var data []hit
		switch {
		case strings.Contains(q, `album:"The Dark Side of the Moon"`):
			// The edition first, as Deezer lists it.
			data = []hit{{1, "The Dark Side Of The Moon (50th Anniversary) [2023 Remaster]", pf}, {2, "The Dark Side of the Moon", pf}}
		case strings.Contains(q, `album:"Animals"`):
			data = []hit{{3, "Animals", pf}}
		case strings.Contains(q, `album:"Infinity"`):
			data = []hit{{4, "Infinity", journey}}
		case strings.Contains(q, `album:"Departure"`):
			data = []hit{{5, "Departure", journey}}
		}
		reply(map[string]any{"data": data})
	case r.URL.Path == "/album/2/tracks":
		reply(map[string]any{"data": []album{{Title: "Speak to Me"}, {Title: "Breathe (In the Air)"}, {Title: "On the Run"}, {Title: "Time"}, {Title: "The Great Gig in the Sky"}, {Title: "Money"}}})
	case r.URL.Path == "/album/3/tracks":
		reply(map[string]any{"data": []album{{Title: "Pigs on the Wing 1"}, {Title: "Dogs"}, {Title: "Pigs (Three Different Ones)"}, {Title: "Sheep"}, {Title: "Pigs on the Wing 2"}}})
	case r.URL.Path == "/album/4/tracks":
		reply(map[string]any{"data": []album{{Title: "Lights"}, {Title: "Feeling That Way"}, {Title: "Anytime"}, {Title: "Wheel in the Sky"}}})
	case r.URL.Path == "/album/5/tracks":
		reply(map[string]any{"data": []album{{Title: "Any Way You Want It"}, {Title: "Walks Like a Lady"}}})
	case r.URL.Path == "/album/248397/tracks":
		// The Xanadu soundtrack, as Deezer lists it on 2026-12-10.
		type listed struct {
			Title  string `json:"title"`
			Artist artist `json:"artist"`
		}
		reply(map[string]any{"data": []listed{
			{"Magic", onj}, {"Suddenly", onj}, {"Dancin'", artist{"The Tubes"}}, {"Suspended In Time", onj},
			{"Whenever You're Away From Me", onj}, {"I'm Alive", elo}, {"The Fall", elo},
			{"Don't Walk Away", elo}, {"All Over The World", elo}, {"Xanadu", onj},
		}})
	case r.URL.Path == "/ws/2/release-group/":
		if broken {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		type group struct {
			Title     string   `json:"title"`
			Primary   string   `json:"primary-type"`
			Secondary []string `json:"secondary-types,omitempty"`
			First     string   `json:"first-release-date"`
			Credit    []artist `json:"artist-credit"`
		}
		query := r.URL.Query().Get("query")
		var groups []group
		switch {
		case strings.Contains(query, `releasegroup:"Animals"`):
			groups = []group{
				{"Animals Test Acetate", "Album", []string{"Demo"}, "2008", []artist{pf}},
				{"Animals", "Album", nil, "1977-01-23", []artist{pf}},
			}
		case strings.Contains(query, `releasegroup:"The Dark Side of the Moon"`), strings.Contains(query, `releasegroup:"The Dark Side Of The Moon"`):
			groups = []group{{"The Dark Side of the Moon", "Album", nil, "1973-03-01", []artist{pf}}}
		case strings.Contains(query, `releasegroup:"Infinity"`):
			groups = []group{{"Infinity", "Album", nil, "1978-01-20", []artist{journey}}}
		case strings.Contains(query, `releasegroup:"Departure"`):
			groups = []group{{"Departure", "Album", nil, "1980-03", []artist{journey}}}
		case strings.Contains(query, `releasegroup:"Revelation"`):
			groups = []group{{"Revelation", "Album", nil, "2008-06-03", []artist{journey}}}
		case strings.Contains(query, `releasegroup:"Captured"`):
			groups = []group{{"Captured", "Album", []string{"Live"}, "1981-01-30", []artist{journey}}}
		case strings.Contains(query, `releasegroup:"Xanadu"`), strings.Contains(query, `releasegroup:"Xanadu: From the Original Motion Picture Soundtrack"`):
			// As on 2026-12-10: three singles called "Xanadu", and the
			// soundtrack, an album whose secondary type is Soundtrack.
			groups = []group{
				{"Xanadu", "Single", nil, "1980", []artist{elo, onj}},
				{"Xanadu", "Single", []string{"Soundtrack"}, "1980", []artist{onj, elo}},
				{"Xanadu: From the Original Motion Picture Soundtrack", "Album", []string{"Soundtrack"}, "1980-06-13", []artist{elo, onj}},
			}
		case strings.Contains(query, `releasegroup:"Relics"`):
			groups = []group{{"Relics", "Album", []string{"Compilation"}, "1971-05-14", []artist{pf}}}
		}
		// Only the soundtrack's id is ever asked about.
		type withID struct {
			group
			ID string `json:"id,omitempty"`
		}
		out := make([]withID, len(groups))
		for i, g := range groups {
			out[i] = withID{group: g}
			if strings.HasPrefix(g.Title, "Xanadu: From") {
				out[i].ID = "xanadu-soundtrack"
			}
		}
		reply(map[string]any{"release-groups": out})
	case r.URL.Path == "/ws/2/recording/":
		if broken {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		query := r.URL.Query().Get("query")
		if !strings.Contains(query, `recording:"Magic"`) || !strings.Contains(query, "secondarytype:soundtrack") {
			reply(map[string]any{"recordings": []any{}})
			return
		}
		// As on 2026-12-12, cut down: the soundtrack among compilations
		// that also have the recording, and the single.
		rel := func(title, primary string, secondary []string, date string) map[string]any {
			return map[string]any{"date": date, "release-group": map[string]any{
				"title": title, "primary-type": primary, "secondary-types": secondary}}
		}
		reply(map[string]any{"recordings": []any{map[string]any{
			"title": "Magic", "artist-credit": []artist{onj},
			"releases": []any{
				rel("Olivia’s Greatest Hits, Vol. 2", "Album", []string{"Compilation"}, "1982"),
				rel("Magic", "Single", []string{"Soundtrack"}, "1980-05"),
				rel("Xanadu: From the Original Motion Picture Soundtrack", "Album", []string{"Soundtrack"}, "1980-06-13"),
				rel("#1 Hits of the ’80s", "Album", []string{"Compilation"}, "2009"),
			},
		}}})
	case r.URL.Path == "/ws/2/release":
		if broken {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		if r.URL.Query().Get("release-group") != "xanadu-soundtrack" || !strings.Contains(r.URL.Query().Get("inc"), "artist-credits") {
			reply(map[string]any{"releases": []any{}})
			return
		}
		// The soundtrack's first release, as MusicBrainz lists it: the
		// side the Pi lost on 2026-12-12, by its artist credits.
		type credit struct {
			Name string `json:"name"`
			Join string `json:"joinphrase"`
		}
		type track struct {
			Title  string   `json:"title"`
			Credit []credit `json:"artist-credit"`
		}
		e, o := []credit{{"Electric Light Orchestra", ""}}, []credit{{"Olivia Newton-John", ""}}
		reply(map[string]any{"releases": []any{map[string]any{"media": []any{
			map[string]any{"tracks": []track{{"Magic", o}, {"Suddenly", []credit{{"Olivia Newton-John", " & "}, {"Cliff Richard", ""}}}}},
			map[string]any{"tracks": []track{{"I'm Alive", e}, {"The Fall", e}, {"Don't Walk Away", e}, {"All Over the World", e},
				{"Xanadu", []credit{{"Olivia Newton-John", " & "}, {"Electric Light Orchestra", ""}}}}},
		}}}})
	default:
		http.NotFound(w, r)
	}
}

func originals(t *testing.T) (*Originals, *catalogs) {
	t.Helper()
	c := &catalogs{t: t}
	srv := httptest.NewServer(c)
	t.Cleanup(srv.Close)
	return &Originals{Deezer: srv.URL, MusicBrainz: srv.URL, HTTP: srv.Client(), UserAgent: "test", gapMB: time.Millisecond}, c
}

func TestTheOriginalAlbumIsTheStudioAlbum(t *testing.T) {
	o, _ := originals(t)
	for _, c := range []struct{ title, hint, want string }{
		// The evening of 2026-10-18: Animals, put on after Dark Side.
		{"Pigs On the Wing, Pt. 1", "", "Animals"},
		{"Dogs", "The Dark Side of the Moon", "Animals"},
		// Not the live album, not the best-of.
		{"Time", "", "The Dark Side of the Moon"},
		// No album from the recognizer, and the anniversary edition listed
		// first: the original.
		{"Speak to Me/Breathe", "", "The Dark Side of the Moon"},
	} {
		got, err := o.Original(context.Background(), "Pink Floyd", c.title, c.hint)
		if err != nil || got != c.want {
			t.Errorf("%q: %q, %v; want %q", c.title, got, err, c.want)
		}
	}
}

// A track that only ever came out on a compilation has no original: the
// caller keeps what the recognizer said.
func TestATrackOnlyOnACompilationHasNoOriginal(t *testing.T) {
	o, _ := originals(t)
	if got, err := o.Original(context.Background(), "Pink Floyd", "See Emily Play", ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %q, %v; want ErrNotFound", got, err)
	}
}

func TestAnAlbumHasWhatIsOnIt(t *testing.T) {
	o, _ := originals(t)
	for _, c := range []struct {
		album, title string
		want         bool
	}{
		{"The Dark Side of the Moon", "Time", true},                     // the other side
		{"The Dark Side of the Moon", "Breathe (In the Air)", true},     // as listed
		{"The Dark Side of the Moon", "Pigs On the Wing, Pt. 1", false}, // another record
		{"Animals", "Pigs On the Wing, Pt. 1", true},
		{"Animals", "Dogs", true},
	} {
		got, err := o.Has(context.Background(), "Pink Floyd", c.album, c.title)
		if err != nil || got != c.want {
			t.Errorf("%s has %q: %v, %v; want %v", c.album, c.title, got, err, c.want)
		}
	}
	if _, err := o.Has(context.Background(), "Pink Floyd", "Wish You Were Here", "Have a Cigar"); !errors.Is(err, ErrNotFound) {
		t.Errorf("an album Deezer does not have: %v, want ErrNotFound", err)
	}
}

func TestAnswersAreHeld(t *testing.T) {
	o, c := originals(t)
	ctx := context.Background()
	o.Original(ctx, "Pink Floyd", "Pigs On the Wing, Pt. 1", "")
	o.Has(ctx, "Pink Floyd", "Animals", "Dogs")
	before := len(c.asked)
	o.Original(ctx, "Pink Floyd", "Pigs On the Wing, Pt. 1", "")
	o.Has(ctx, "Pink Floyd", "Animals", "Sheep")
	o.Has(ctx, "Pink Floyd", "Wish You Were Here", "Have a Cigar")
	o.Has(ctx, "Pink Floyd", "Wish You Were Here", "Welcome to the Machine")
	// Three more: the album Deezer does not have, asked for by its name and
	// then by the track, then of MusicBrainz, once, and remembered.
	if after := len(c.asked); after != before+3 {
		t.Errorf("asked %d more times, want 3: %v", after-before, c.asked[before:])
	}
}

// MusicBrainz down: nothing is known to be an original, and the first album
// Deezer names that does not say it is an edition is taken.
func TestWithoutMusicBrainzTheFirstPlainAlbumIsTaken(t *testing.T) {
	o, c := originals(t)
	c.mbBroken = true
	got, err := o.Original(context.Background(), "Pink Floyd", "Speak to Me/Breathe", "")
	if err != nil || got != "The Dark Side of the Moon" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestSameTrack(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"Pigs on the Wing 1", "Pigs On the Wing, Pt. 1", true},
		{"Pigs on the Wing (Part One)", "Pigs on the Wing 1", true},
		{"Pigs on the Wing 1", "Pigs on the Wing 2", false},
		{"Time", "Time - 2011 Remaster", true},
		{"Time (Live)", "Time", true},
		{"Speak to Me", "Speak to Me/Breathe", true},
		{"Time", "Timeless", false},
		{"Money", "Time", false},
		{"Us", "Us and Them", false}, // one word is not enough to be the start of another
		{"", "Time", false},
	} {
		if got := SameTrack(c.a, c.b); got != c.want {
			t.Errorf("SameTrack(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

// The album the recognizer named, carried over from the record before, is
// not taken when its own track list says the track is not on it.
func TestACarriedOverAlbumIsNotTaken(t *testing.T) {
	o, _ := originals(t)
	if got, err := o.Original(context.Background(), "Pink Floyd", "Have a Cigar", "The Dark Side of the Moon"); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %q, %v; want ErrNotFound", got, err)
	}
	// Nor is another whose track list lacks it.
	if got, err := o.Original(context.Background(), "Pink Floyd", "Have a Cigar", "Animals"); err == nil {
		t.Errorf("Animals does not have it either, got %q", got)
	}
}

// The catalog can leave out the record itself. The album the recognizer
// named is asked about beside the catalog's, and an original it names wins
// by its date: Infinity (1978), not the 2008 re-recording, and not Alive in
// America, a live album MusicBrainz does not know.
func TestTheRecognizersOriginalIsWeighedBesideTheCatalogs(t *testing.T) {
	o, _ := originals(t)
	if got, err := o.Original(context.Background(), "Journey", "Wheel In the Sky", "Infinity"); err != nil || got != "Infinity" {
		t.Errorf("got %q, %v; want Infinity", got, err)
	}
}

// Beside the catalog's albums, the recognizer's counts only if its track list
// has the track: an album carried over from the record before does not win
// by being older.
func TestTheRecognizersAlbumWithoutTheTrackIsNotWeighed(t *testing.T) {
	o, _ := originals(t)
	if got, err := o.Original(context.Background(), "Journey", "Wheel In the Sky", "Departure"); err != nil || got != "Revelation" {
		t.Errorf("got %q, %v; want Revelation, the catalog's only original", got, err)
	}
}

// The evening of 2026-12-10: side two of the Xanadu soundtrack, which is not
// in the collection. The recognizer heard "All Over the World" on the
// soundtrack, and a compilation MusicBrainz does not know was named instead
// (#125). MusicBrainz files the soundtrack as an album of type Soundtrack,
// which is an original, under a title that is not its short name.
const xanadu = "Xanadu (From the Original Motion Picture Soundtrack)"

func TestASoundtrackIsAnOriginal(t *testing.T) {
	o, _ := originals(t)
	got, err := o.Original(context.Background(), "Electric Light Orchestra", "All Over the World", xanadu)
	if err != nil || got != xanadu {
		t.Errorf("got %q, %v; want the soundtrack, as heard", got, err)
	}
}

// Deezer's "Xanadu" and the recognizer's "Xanadu (From the Original Motion
// Picture Soundtrack)" are one search at MusicBrainz, and it is made once: on
// the Pi, the second was refused, and the compilation Deezer also names was
// taken (CHG-0051).
func TestOneSearchAnswersForBothNamesOfTheSoundtrack(t *testing.T) {
	o, c := originals(t)
	c.mbOnce = true
	got, err := o.Original(context.Background(), "Electric Light Orchestra", "All Over the World", xanadu)
	if err != nil || got != xanadu {
		t.Errorf("got %q, %v; want the soundtrack, as heard", got, err)
	}
	searches := 0
	for _, a := range c.asked {
		if strings.Contains(a, "Xanadu") && strings.HasPrefix(a, "/ws/2/") {
			searches++
		}
	}
	if searches != 1 {
		t.Errorf("MusicBrainz asked for Xanadu %d times, want once", searches)
	}
}

// The singles called "Xanadu" are not the album "Xanadu (From the Original
// Motion Picture Soundtrack)", and the album's answer is not theirs.
func TestAnAlbumIsNotTheSingleCalledAfterIt(t *testing.T) {
	o, _ := originals(t)
	ctx := context.Background()
	single, err := o.kind(ctx, "Electric Light Orchestra", "Xanadu")
	if err != nil || !single.known || single.original {
		t.Errorf("Xanadu: %+v, %v; want known, and not an original", single, err)
	}
	album, err := o.kind(ctx, "Electric Light Orchestra", xanadu)
	if err != nil || !album.original || album.released != "1980-06-13" {
		t.Errorf("the soundtrack: %+v, %v; want an original of 1980-06-13", album, err)
	}
}

// Deezer files the soundtrack under Various Artists. Found by one of its
// tracks, its track list then answers for the next, by whoever it is: the
// title song is Olivia Newton-John's, on ELO's side. Pilot's "Magic" is not
// on it, though Olivia Newton-John's "Magic" is.
func TestARecordWithSeveralArtistsHasEachOfTheirTracks(t *testing.T) {
	o, _ := originals(t)
	ctx := context.Background()
	elo := "Electric Light Orchestra"
	if has, err := o.Has(ctx, elo, xanadu, "All Over the World"); err != nil || !has {
		t.Fatalf("All Over the World: %v, %v; want on it", has, err)
	}
	for _, c := range []struct {
		artist, title string
		want          bool
	}{
		{"Olivia Newton-John", "Xanadu (feat. Electric Light Orchestra)", true},
		{"Olivia Newton-John", "Xanadu", true},
		{elo, "I'm Alive", true},
		{"Olivia Newton-John", "Magic", true},
		{"Pilot", "Magic", false},
		{"Olivia Newton-John", "Physical", false},
	} {
		if got, err := o.On(ctx, elo, xanadu, c.artist, c.title); err != nil || got != c.want {
			t.Errorf("%s, %q: %v, %v; want %v", c.artist, c.title, got, err, c.want)
		}
	}
}

// The evening of 2026-12-12: "I'm Alive" named the record "Xanadu: From the
// Original Motion Picture Soundtrack", MusicBrainz's name, which Deezer's
// search does not find, nor does it find the record by "The Fall". The next
// track was named as ELO's Time. MusicBrainz lists the record's tracks, and
// each of side two's is on it, by its own artist; Pilot's "Magic" is not.
func TestARecordDeezerCannotFindIsListedByMusicBrainz(t *testing.T) {
	o, c := originals(t)
	ctx := context.Background()
	elo, onj := "Electric Light Orchestra", "Olivia Newton-John"
	record := "Xanadu: From the Original Motion Picture Soundtrack"
	for _, tr := range []struct {
		artist, title string
		want          bool
	}{
		{elo, "The Fall", true},
		{elo, "Don't Walk Away", true},
		{onj, "Xanadu", true},
		{"Pilot", "Magic", false},
		{elo, "Mr. Blue Sky", false},
	} {
		got, err := o.On(ctx, elo, record, tr.artist, tr.title)
		if err != nil || got != tr.want {
			t.Errorf("%s %q: %v, %v; want %v", tr.artist, tr.title, got, err, tr.want)
		}
	}
	// 02:04 that night: the title song, Olivia Newton-John's, after ELO's
	// "All Over the World" was held under the recognizer's name. It was
	// named "Xanadu 45", the single.
	if got, err := o.On(ctx, elo, xanadu, onj, "Xanadu"); err != nil || !got {
		t.Errorf("the title song, under the recognizer's name: %v, %v", got, err)
	}
	releases := 0
	for _, a := range c.asked {
		if strings.HasPrefix(a, "/ws/2/release?") {
			releases++
		}
	}
	if releases != 1 {
		t.Errorf("MusicBrainz asked for the record's tracks %d times, want once", releases)
	}
}

// MusicBrainz busy is not "the record has no tracks": it is asked again for
// the next track, and not taken for a record the track is not on.
func TestABusyMusicBrainzIsNotRemembered(t *testing.T) {
	o, c := originals(t)
	ctx := context.Background()
	c.mbBroken = true
	if _, err := o.On(ctx, "Electric Light Orchestra", "Xanadu: From the Original Motion Picture Soundtrack", "Electric Light Orchestra", "The Fall"); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v; want MusicBrainz's failure", err)
	}
	c.mu.Lock()
	c.mbBroken = false
	c.mu.Unlock()
	if on, err := o.On(ctx, "Electric Light Orchestra", "Xanadu: From the Original Motion Picture Soundtrack", "Electric Light Orchestra", "Don't Walk Away"); err != nil || !on {
		t.Fatalf("got %v, %v", on, err)
	}
}

// Side two in order, as on 2026-12-12: a track Deezer cannot place the
// record by, then one it can. The first answer is not remembered as "the
// record has no tracks", which left the next one to the compilation.
func TestSideTwoInOrder(t *testing.T) {
	o, _ := originals(t)
	ctx := context.Background()
	elo := "Electric Light Orchestra"
	for _, title := range []string{"Don't Walk Away", "All Over the World"} {
		got, err := o.Original(ctx, elo, title, xanadu)
		if err != nil || got != xanadu {
			t.Errorf("%q: %q, %v; want the soundtrack, as heard", title, got, err)
		}
	}
}

// The evening of 2026-12-12: "Magic (Remastered 2022)", heard as from a
// best-of. Deezer finds it only on her best-ofs and live albums. It first
// came out on the Xanadu soundtrack, which MusicBrainz files as one.
func TestASongFromAFilmIsOnItsSoundtrack(t *testing.T) {
	o, _ := originals(t)
	got, err := o.Original(context.Background(), "Olivia Newton-John", "Magic (Remastered 2022)",
		"Olivia's Greatest Hits (Vol. 2 / Deluxe Edition / Remastered)")
	if err != nil || got != "Xanadu: From the Original Motion Picture Soundtrack" {
		t.Errorf("got %q, %v; want the soundtrack", got, err)
	}
}

// A song from no film is asked about once, and is not given one.
func TestASongFromNoFilmHasNoSoundtrack(t *testing.T) {
	o, c := originals(t)
	if got, err := o.Original(context.Background(), "Pink Floyd", "Time", ""); err != nil || got != "The Dark Side of the Moon" {
		t.Errorf("got %q, %v", got, err)
	}
	for _, a := range c.asked {
		if strings.HasPrefix(a, "/ws/2/recording/") {
			t.Errorf("asked for a soundtrack with an original named: %s", a)
		}
	}
}
