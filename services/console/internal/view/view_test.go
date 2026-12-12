package view

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"testing"
	"time"
)

// picture is a real, small PNG, so that what is sniffed is what a cover is.
func picture(t *testing.T, shade uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range img.Pix {
		img.Pix[i] = shade
	}
	img.Set(0, 0, color.RGBA{shade, 0, 0, 255})
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

const bloodshot = `{"v":1,"source":"itunes","player":"itunes","state":"playing",
  "track":{"title":"House Party","artist":"The J. Geils Band","album":"Bloodshot","duration_ms":250000},
  "position_ms":1000,"changed_at":"2026-10-11T15:00:00Z","art":{"sha256":"abc","from":"player"}}`

const reaper = `{"v":1,"source":"spotify","player":"spotify","state":"playing",
  "track":{"title":"(Don't Fear) The Reaper","artist":"Blue Öyster Cult","album":"Agents Of Fortune"},
  "changed_at":"2026-10-11T15:05:00Z"}`

func TestTheCurrentTrackIsRead(t *testing.T) {
	v := New("eds")
	if !v.Apply("eds/nowplaying/current", []byte(bloodshot)) {
		t.Fatal("a new current track is a change")
	}
	c := v.Snapshot().Current
	if c == nil || c.State != "playing" || c.Player != "itunes" || c.Track.Title != "House Party" ||
		c.Track.Album != "Bloodshot" || c.Cover != "abc" || c.CoverFrom != "player" || *c.PositionMS != 1000 {
		t.Fatalf("got %+v", c)
	}
}

func TestWhatCannotBeReadChangesNothing(t *testing.T) {
	v := New("eds")
	v.Apply("eds/nowplaying/current", []byte(bloodshot))

	for name, payload := range map[string]string{
		"not json":         `playing`,
		"another version":  `{"v":2,"state":"playing"}`,
		"no version":       `{"state":"playing"}`,
		"an unknown state": `{"v":1,"state":"rewinding"}`,
	} {
		if v.Apply("eds/nowplaying/current", []byte(payload)) {
			t.Errorf("%s was taken as a change", name)
		}
	}
	if c := v.Snapshot().Current; c == nil || c.Track.Title != "House Party" {
		t.Fatalf("the picture was disturbed: %+v", c)
	}

	// Somebody else's topics are not this tenant's business.
	if v.Apply("other/nowplaying/current", []byte(reaper)) || v.Apply("eds/unknown/thing", []byte("x")) {
		t.Fatal("a topic that is not ours was taken")
	}
}

func TestTheLitCoverIsKeptAndServedByItsHash(t *testing.T) {
	v := New("eds")
	img := picture(t, 200)
	if !v.Apply("eds/nowplaying/current/art", img) {
		t.Fatal("a cover is a change")
	}
	if v.Apply("eds/nowplaying/current/art", img) {
		t.Fatal("the same cover again is not")
	}
	sha := v.Snapshot().LitCover
	got, mime, ok := v.Cover(sha)
	if !ok || mime != "image/png" || !bytes.Equal(got, img) {
		t.Fatalf("cover: ok=%v mime=%q", ok, mime)
	}
	if _, _, ok := v.Cover("some-other-hash"); ok {
		t.Fatal("a cover was served under a hash that is not its own")
	}

	// An empty retained message is how a topic is cleared.
	if !v.Apply("eds/nowplaying/current/art", nil) || v.Snapshot().LitCover != "" {
		t.Fatal("clearing the topic did not clear the cover")
	}
}

func TestOnlyAPictureIsKeptAsACover(t *testing.T) {
	v := New("eds")
	for name, payload := range map[string][]byte{
		"a web page": []byte("<!doctype html><script>alert(1)</script>"),
		"an svg":     []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"text":       []byte("not a cover"),
		"too big":    append(picture(t, 1), make([]byte, MaxCover)...),
	} {
		if v.Apply("eds/nowplaying/current/art", payload) || v.Snapshot().LitCover != "" {
			t.Errorf("%s was kept as a cover", name)
		}
	}
}

// Spotify is reported without its cover (ADR-0016): the current track then
// names none, and the cover held is the one the stand was last lit from.
func TestACoverlessTrackLeavesTheLitCoverAlone(t *testing.T) {
	v := New("eds")
	v.Apply("eds/nowplaying/current/art", picture(t, 200))
	lit := v.Snapshot().LitCover
	v.Apply("eds/nowplaying/current", []byte(reaper))

	s := v.Snapshot()
	if s.Current.Cover != "" || s.LitCover != lit {
		t.Fatalf("current names %q, lit is %q (was %q)", s.Current.Cover, s.LitCover, lit)
	}
}

func TestSourcesAndTheirPresence(t *testing.T) {
	v := New("eds")
	v.Apply("eds/nowplaying/source/spotify/status", []byte("online"))
	v.Apply("eds/nowplaying/source/itunes/state", []byte(bloodshot))
	v.Apply("eds/nowplaying/source/itunes/status", []byte("offline"))
	if v.Apply("eds/nowplaying/source/itunes/status", []byte("offline")) {
		t.Fatal("presence repeated is not a change")
	}
	if v.Apply("eds/nowplaying/source/itunes/status", []byte("maybe")) {
		t.Fatal("presence is online or offline")
	}

	s := v.Snapshot().Sources
	if len(s) != 2 || s[0].ID != "itunes" || s[1].ID != "spotify" {
		t.Fatalf("sources %+v", s)
	}
	if *s[0].Online || s[0].Now.Track.Album != "Bloodshot" || !*s[1].Online || s[1].Now != nil {
		t.Fatalf("sources %+v", s)
	}
}

func TestAStandsSceneStateAndPresence(t *testing.T) {
	v := New("eds")
	scene := `{"v":1,"effect":"breathe","speed":0.4,"brightness":0.8,
	  "palette":[{"rgb":[201,0,39],"weight":0.65},{"rgb":[172,0,48],"weight":0.35}]}`
	if !v.Apply("eds/lightstand/lp-stand-01/scene", []byte(scene)) {
		t.Fatal("a scene is a change")
	}
	v.Apply("eds/lightstand/lp-stand-01/state", []byte(`{"v":1,"effect":"breathe","colors":2,"brightness":0.80}`))
	v.Apply("eds/lightstand/lp-stand-01/status", []byte("online"))

	stands := v.Snapshot().Stands
	if len(stands) != 1 {
		t.Fatalf("stands %+v", stands)
	}
	st := stands[0]
	if st.ID != "lp-stand-01" || !*st.Online || st.Scene.Effect != "breathe" || len(st.Scene.Palette) != 2 ||
		st.Scene.Palette[0].RGB != [3]uint8{201, 0, 39} || st.Applied.Colors != 2 {
		t.Fatalf("stand %+v scene %+v", st, st.Scene)
	}
}

func TestABeaconsPresence(t *testing.T) {
	v := New("eds")
	if v.Apply("eds/beacon/turntable-power-01/status", []byte("on")) {
		t.Fatal("a word that is neither online nor offline is not a change")
	}
	if got := v.Snapshot().Beacons; len(got) != 0 {
		t.Fatalf("a beacon was made from a word that says nothing: %+v", got)
	}

	if !v.Apply("eds/beacon/turntable-power-01/status", []byte("online")) {
		t.Fatal("a beacon coming on is a change")
	}
	if v.Apply("eds/beacon/turntable-power-01/status", []byte("online")) {
		t.Fatal("said twice is not a change")
	}
	v.Apply("eds/beacon/another-01/status", []byte("offline"))

	got := v.Snapshot().Beacons
	if len(got) != 2 || got[0].ID != "another-01" || *got[0].Online ||
		got[1].ID != "turntable-power-01" || !*got[1].Online {
		t.Fatalf("beacons %+v", got)
	}
}

func TestAScreensPresence(t *testing.T) {
	v := New("eds")
	if v.Apply("eds/screen/cover-screen-01/status", []byte("")) {
		t.Fatal("an emptied topic is not a change")
	}
	if !v.Apply("eds/screen/cover-screen-01/status", []byte("online")) {
		t.Fatal("a screen coming on is a change")
	}
	v.Apply("eds/screen/cover-screen-01/status", []byte("offline"))

	got := v.Snapshot().Screens
	if len(got) != 1 || got[0].ID != "cover-screen-01" || *got[0].Online {
		t.Fatalf("screens %+v", got)
	}
}

func TestASceneIsHeldToWhatAStandWouldTake(t *testing.T) {
	v := New("eds")
	if v.Apply("eds/lightstand/a/scene", []byte(`{"v":1,"effect":"solid","palette":[]}`)) {
		t.Fatal("a scene with no colors was taken")
	}
	if v.Apply("eds/lightstand/a/scene", []byte(`{"v":2,"effect":"solid","palette":[{"rgb":[1,2,3],"weight":1}]}`)) {
		t.Fatal("a scene of another version was taken")
	}

	many := `{"v":1,"effect":"sweep","speed":7,"brightness":-1,"palette":[` +
		`{"rgb":[1,1,1],"weight":0.1},{"rgb":[2,2,2],"weight":0.1},{"rgb":[3,3,3],"weight":0.1},` +
		`{"rgb":[4,4,4],"weight":0.1},{"rgb":[5,5,5],"weight":0.1},{"rgb":[6,6,6],"weight":0.1},` +
		`{"rgb":[7,7,7],"weight":0.1},{"rgb":[8,8,8],"weight":0.1},{"rgb":[9,9,9],"weight":0.2}]}`
	v.Apply("eds/lightstand/a/scene", []byte(many))
	scene := v.Snapshot().Stands[0].Scene
	if len(scene.Palette) != 8 || scene.Speed != 1 || scene.Brightness != 0 {
		t.Fatalf("scene %+v", scene)
	}
}

func TestServices(t *testing.T) {
	v := New("eds")
	v.Apply("eds/lightd/status", []byte("online"))
	v.Apply("eds/nowplaying/status", []byte("offline"))
	s := v.Snapshot().Services
	if s["lightd"] != "online" || s["nowplayd"] != "offline" {
		t.Fatalf("services %v", s)
	}
}

func TestRecentPlaysAreNewTracksPlaying(t *testing.T) {
	v := New("eds")
	clock := time.Date(2026, 10, 11, 15, 0, 0, 0, time.UTC)
	v.now = func() time.Time { clock = clock.Add(time.Minute); return clock }

	paused := `{"v":1,"source":"itunes","player":"itunes","state":"paused","track":{"title":"House Party","artist":"The J. Geils Band","album":"Bloodshot"}}`
	v.Apply("eds/nowplaying/current", []byte(paused)) // found paused at start-up: not a play
	v.Apply("eds/nowplaying/current", []byte(bloodshot))
	v.Apply("eds/nowplaying/current", []byte(bloodshot)) // position moved on
	v.Apply("eds/nowplaying/current", []byte(paused))
	v.Apply("eds/nowplaying/current", []byte(bloodshot)) // resumed: the same play
	v.Apply("eds/nowplaying/current", []byte(reaper))

	recent := v.Snapshot().Recent
	if len(recent) != 2 || recent[0].Track.Title != "(Don't Fear) The Reaper" || recent[0].Player != "spotify" ||
		recent[1].Track.Title != "House Party" || !recent[0].At.After(recent[1].At) {
		t.Fatalf("recent %+v", recent)
	}

	for i := 0; i < keepRecent+10; i++ {
		v.Apply("eds/nowplaying/current", []byte(bloodshot))
		v.Apply("eds/nowplaying/current", []byte(reaper))
	}
	if n := len(v.Snapshot().Recent); n != keepRecent {
		t.Fatalf("kept %d plays, want %d", n, keepRecent)
	}
}

func TestASnapshotEncodesAndIsItsOwnCopy(t *testing.T) {
	v := New("eds")
	empty, err := json.Marshal(v.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	// A page given an empty picture must find lists, not nulls.
	for _, want := range []string{`"sources":[]`, `"stands":[]`, `"recent":[]`, `"services":{}`} {
		if !bytes.Contains(empty, []byte(want)) {
			t.Errorf("empty snapshot lacks %s: %s", want, empty)
		}
	}

	v.Apply("eds/nowplaying/current", []byte(bloodshot))
	snap := v.Snapshot()
	snap.Current.State = "tampered"
	if v.Snapshot().Current.State != "playing" {
		t.Fatal("changing a snapshot changed the view")
	}
}

func TestTopicsCoverWhatApplyReads(t *testing.T) {
	want := map[string]bool{
		"eds/nowplaying/current": true, "eds/nowplaying/current/art": true, "eds/nowplaying/status": true,
		"eds/nowplaying/source/+/state": true, "eds/nowplaying/source/+/status": true,
		"eds/nowplaying/source/+/input": true,
		"eds/lightstand/+/scene":        true, "eds/lightstand/+/state": true, "eds/lightstand/+/status": true,
		"eds/lightd/status": true, "eds/beacon/+/status": true,
		"eds/screen/+/status": true, "eds/nowplaying/stand": true,
		"eds/nowplaying/source/spotify/switch": true,
	}
	got := Topics("eds")
	if len(got) != len(want) {
		t.Fatalf("topics %v", got)
	}
	for _, topic := range got {
		if !want[topic] {
			t.Errorf("unexpected topic %s", topic)
		}
	}
}

// ADR-0034: a broker keeps a stored online after the part that said it is
// gone, so a stored online is a claim, and only a live one is online.
func TestAStoredOnlineIsOnlyAClaim(t *testing.T) {
	v := New("eds")
	if !v.ApplyStored("eds/lightstand/lp-stand-01/status", []byte("online")) {
		t.Fatal("a claim is a change")
	}
	st := v.Snapshot().Stands[0]
	if st.State != PresenceClaimed || st.Online != nil {
		t.Fatalf("stand = %+v, want claimed and not online", st)
	}

	if !v.Apply("eds/lightstand/lp-stand-01/status", []byte("online")) {
		t.Fatal("heard live is a change")
	}
	st = v.Snapshot().Stands[0]
	if st.State != PresenceOnline || st.Online == nil || !*st.Online {
		t.Fatalf("stand = %+v, want online", st)
	}

	// A reconnect brings the stored copy back: it takes nothing away.
	if v.ApplyStored("eds/lightstand/lp-stand-01/status", []byte("online")) {
		t.Error("a stored copy of what was heard live changed the picture")
	}
}

func TestPresenceLapsesUnlessSaidAgain(t *testing.T) {
	now := time.Date(2026, 10, 16, 12, 0, 0, 0, time.UTC)
	v := New("eds")
	v.now = func() time.Time { return now }

	v.ApplyStored("eds/beacon/turntable-power-01/status", []byte("online"))
	v.Apply("eds/screen/cover-screen-01/status", []byte("online"))
	v.Apply("eds/lightd/status", []byte("online"))

	now = now.Add(60 * time.Second)
	v.Apply("eds/screen/cover-screen-01/status", []byte("online")) // the repeat
	if v.Expire() {
		t.Fatal("lapsed after sixty seconds")
	}

	now = now.Add(30 * time.Second)
	if !v.Expire() {
		t.Fatal("nothing lapsed after ninety seconds")
	}
	snap := v.Snapshot()
	if b := snap.Beacons[0]; b.State != PresenceUnheard || b.Online != nil {
		t.Errorf("beacon = %+v, want unheard", b)
	}
	if s := snap.Screens[0]; s.State != PresenceOnline {
		t.Errorf("screen = %+v, want online: it was said again", s)
	}
	if snap.Services["lightd"] != PresenceUnheard {
		t.Errorf("lightd = %q, want unheard", snap.Services["lightd"])
	}
	if v.Expire() {
		t.Error("lapsed twice")
	}
}

func TestOfflineCountsStoredOrLive(t *testing.T) {
	v := New("eds")
	v.ApplyStored("eds/screen/cover-screen-01/status", []byte("offline"))
	s := v.Snapshot().Screens[0]
	if s.State != PresenceOffline || s.Online == nil || *s.Online {
		t.Fatalf("screen = %+v, want offline", s)
	}
	v.Apply("eds/screen/cover-screen-01/status", []byte("online"))
	v.Apply("eds/screen/cover-screen-01/status", []byte("offline"))
	if s := v.Snapshot().Screens[0]; s.State != PresenceOffline {
		t.Fatalf("screen = %+v, want offline", s)
	}
}

func TestPresenceIsOnThePage(t *testing.T) {
	v := New("eds")
	v.ApplyStored("eds/lightstand/lp-stand-01/status", []byte("online"))
	out, err := json.Marshal(v.Snapshot().Stands[0])
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"id":"lp-stand-01","presence":"claimed"}` {
		t.Errorf("json = %s", out)
	}
}

// ADR-0039: the stand's setting is read from the bus, and anything but "all"
// is records, as it is to nowplayd.
func TestTheStandsSettingIsReadAndDefaultsToRecords(t *testing.T) {
	v := New("eds")
	if got := v.Snapshot().StandSources; got != StandRecords {
		t.Fatalf("before anything is heard: %q", got)
	}
	if !v.ApplyStored("eds/nowplaying/stand", []byte(`{"v":1,"sources":"all"}`)) || v.Snapshot().StandSources != StandAll {
		t.Fatalf("all was not taken: %q", v.Snapshot().StandSources)
	}
	if v.Apply("eds/nowplaying/stand", []byte(`{"v":1,"sources":"all"}`)) {
		t.Error("the same setting again was a change")
	}
	for _, payload := range []string{``, `{"v":1,"sources":"everything"}`, `{"v":2,"sources":"all"}`, `all`} {
		v.Apply("eds/nowplaying/stand", []byte(`{"v":1,"sources":"all"}`))
		if !v.Apply("eds/nowplaying/stand", []byte(payload)) || v.Snapshot().StandSources != StandRecords {
			t.Errorf("%q: %q", payload, v.Snapshot().StandSources)
		}
	}
	if payload, err := EncodeStand(StandAll); err != nil || string(payload) != `{"v":1,"sources":"all"}` {
		t.Errorf("encoded %s, %v", payload, err)
	}
	if _, err := EncodeStand("everything"); err == nil {
		t.Error("encoded a word nobody reads")
	}
}

// ADR-0051: whether Spotify's driver is switched on is read as the agent
// reads it, and nothing, or anything unreadable, is off.
func TestSpotifysSwitchIsReadAndDefaultsToOff(t *testing.T) {
	v := New("eds")
	if got := v.Snapshot().SpotifyDriver; got != DriverOff {
		t.Fatalf("before anything is heard: %q", got)
	}
	topic := SpotifySwitchTopic("eds")
	if !v.ApplyStored(topic, []byte(`{"v":1,"driver":"on"}`)) || v.Snapshot().SpotifyDriver != DriverOn {
		t.Fatalf("on was not taken: %q", v.Snapshot().SpotifyDriver)
	}
	if v.Apply(topic, []byte(`{"v":1,"driver":"on"}`)) {
		t.Error("the same setting again was a change")
	}
	for _, payload := range []string{``, `{"v":1,"driver":"yes"}`, `{"v":2,"driver":"on"}`, `on`} {
		v.Apply(topic, []byte(`{"v":1,"driver":"on"}`))
		if !v.Apply(topic, []byte(payload)) || v.Snapshot().SpotifyDriver != DriverOff {
			t.Errorf("%q: %q", payload, v.Snapshot().SpotifyDriver)
		}
	}
	// A source's switch is not one of its reports: it puts no source on the page.
	if len(v.Snapshot().Sources) != 0 {
		t.Errorf("the switch made a source: %+v", v.Snapshot().Sources)
	}
	if payload, err := EncodeSwitch(DriverOn); err != nil || string(payload) != `{"v":1,"driver":"on"}` {
		t.Errorf("encoded %s, %v", payload, err)
	}
	if _, err := EncodeSwitch("yes"); err == nil {
		t.Error("encoded a word nobody reads")
	}
}

// The amplifier's tape selector dropped the left channel (ADR-0048): the
// driver says so, and the page is told which. A word it does not know is not
// guessed at.
func TestASilentChannelIsShown(t *testing.T) {
	v := New("eds")
	if !v.Apply("eds/nowplaying/source/turntable/input", []byte(`{"v":1,"silent":"left","left_db":-90.3,"right_db":-24.1,"changed_at":"2026-10-26T01:34:12Z"}`)) {
		t.Fatal("the input was not taken")
	}
	src := v.Snapshot().Sources[0]
	if src.ID != "turntable" || src.Input == nil || src.Input.Silent != "left" || src.Input.RightDB != -24.1 {
		t.Fatalf("got %+v", src)
	}
	if v.Apply("eds/nowplaying/source/turntable/input", []byte(`{"v":1,"silent":"both"}`)) {
		t.Error("a word that is not one of the three was taken")
	}
}

// The evening of 2026-12-11: the turntable switched on, a record playing in
// the room, and nothing reaching the driver, the tape selector having
// dropped both channels. Two minutes on with nothing heard is said; music
// heard, or the turntable switched off, takes it away.
func TestATurntableOnAndNotHeard(t *testing.T) {
	v := New("eds")
	now := time.Date(2026, 12, 12, 1, 37, 50, 0, time.UTC)
	v.now = func() time.Time { return now }
	beacon := func(word string) { v.Apply("eds/beacon/turntable-power-01/status", []byte(word)) }
	state := func(word string) {
		v.Apply("eds/nowplaying/source/turntable/state", []byte(`{"v":1,"source":"turntable","player":"turntable","state":"`+word+`","changed_at":"2026-12-12T01:37:54Z"}`))
	}
	on := true
	// The clock runs in steps of thirty seconds or less, and the beacon
	// and the driver say they are there at each, as they do (ADR-0034).
	wait := func(d time.Duration) {
		for d > 0 {
			step := min(d, 30*time.Second)
			now, d = now.Add(step), d-step
			v.Apply("eds/nowplaying/source/turntable/status", []byte("online"))
			if on {
				v.Apply("eds/beacon/turntable-power-01/status", []byte("online"))
			}
			v.Expire()
		}
	}
	heard := func() []NothingHeard {
		v.Expire()
		return v.Snapshot().NothingHeard
	}
	v.Apply("eds/nowplaying/source/turntable/status", []byte("online"))
	beacon("online")
	state("stopped")

	wait(NothingHeardAfter - time.Second)
	if got := heard(); len(got) != 0 {
		t.Fatalf("said too soon: %+v", got)
	}
	wait(time.Second)
	got := heard()
	if len(got) != 1 || got[0].Source != "turntable" || got[0].Switch != "turntable-power-01" ||
		!got[0].Since.Equal(time.Date(2026, 12, 12, 1, 37, 50, 0, time.UTC)) {
		t.Fatalf("got %+v", got)
	}

	// The selector worked: music, and it is gone.
	state("playing")
	if got := heard(); len(got) != 0 {
		t.Fatalf("still said while playing: %+v", got)
	}
	// The side ends and the record is turned over: not two minutes yet.
	wait(20 * time.Minute)
	state("stopped")
	wait(time.Minute)
	if got := heard(); len(got) != 0 {
		t.Fatalf("said while the record was turned over: %+v", got)
	}
	wait(time.Minute)
	if got := heard(); len(got) != 1 {
		t.Fatalf("not said two minutes after the music: %+v", got)
	}

	// Switched off: a turntable that is off is not expected to be heard.
	beacon("offline")
	on = false
	if got := heard(); len(got) != 0 {
		t.Fatalf("said with the turntable off: %+v", got)
	}
	// On again, the two minutes start again.
	beacon("online")
	on = true
	wait(time.Minute)
	if got := heard(); len(got) != 0 {
		t.Fatalf("said a minute after switching on: %+v", got)
	}
}

// A driver that is down is shown as down already, and is not also said to
// hear nothing.
func TestADriverThatIsDownIsNotAlsoUnheard(t *testing.T) {
	v := New("eds")
	now := time.Date(2026, 12, 12, 1, 0, 0, 0, time.UTC)
	v.now = func() time.Time { return now }
	v.Apply("eds/nowplaying/source/turntable/status", []byte("offline"))
	v.Apply("eds/beacon/turntable-power-01/status", []byte("online"))
	now = now.Add(10 * time.Minute)
	v.Expire()
	if got := v.Snapshot().NothingHeard; len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}
