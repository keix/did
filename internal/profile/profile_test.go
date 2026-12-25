package profile

import (
	"math"
	"testing"
	"time"

	"github.com/keix/did/internal/core"
)

var at = time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestAge(t *testing.T) {
	cases := []struct {
		birth time.Time
		want  int
	}{
		{date(2000, time.January, 1), 26},   // birthday passed
		{date(2000, time.December, 26), 26}, // birthday today
		{date(2000, time.December, 27), 25}, // birthday tomorrow
		{time.Time{}, 0},                    // not stated
	}

	for _, c := range cases {
		p := &Profile{Birthdate: c.birth}
		if got := p.Age(at); got != c.want {
			t.Errorf("Age(%v) = %d, want %d", c.birth.Format(time.DateOnly), got, c.want)
		}
	}
}

func TestAccepts(t *testing.T) {
	tokyo := Location{Label: "Tokyo", Lat: 35.68, Lon: 139.69}
	osaka := Location{Label: "Osaka", Lat: 34.69, Lon: 135.50}

	me := &Profile{
		UserID:   core.NewID(),
		Location: tokyo,
		Seeking:  Seeking{MinAge: 25, MaxAge: 35, WithinKM: 50},
	}
	near := &Profile{UserID: core.NewID(), Location: tokyo, Birthdate: date(1996, time.March, 1)}
	far := &Profile{UserID: core.NewID(), Location: osaka, Birthdate: date(1996, time.March, 1)}
	young := &Profile{UserID: core.NewID(), Location: tokyo, Birthdate: date(2006, time.March, 1)}
	nowhere := &Profile{UserID: core.NewID(), Birthdate: date(1996, time.March, 1)}

	if !me.Accepts(near, at) {
		t.Error("rejected a candidate inside every limit")
	}
	if me.Accepts(far, at) {
		t.Error("accepted a candidate 400km away with a 50km limit")
	}
	if me.Accepts(young, at) {
		t.Error("accepted a candidate below the age limit")
	}
	if me.Accepts(me, at) {
		t.Error("accepted oneself")
	}
	// Unstated location is infinitely far, so a distance limit excludes it
	// rather than quietly letting it through.
	if me.Accepts(nowhere, at) {
		t.Error("accepted a candidate who has not said where they are")
	}

	// An unstated age cannot be filtered on, and is not held against anyone.
	ageless := &Profile{UserID: core.NewID(), Location: tokyo}
	if !me.Accepts(ageless, at) {
		t.Error("rejected a candidate who has not stated an age")
	}
}

func TestAcceptsGender(t *testing.T) {
	me := &Profile{UserID: core.NewID(), Seeking: Seeking{Genders: []string{"woman", "nonbinary"}}}

	for _, gender := range []string{"woman", "Woman", "nonbinary"} {
		if !me.Accepts(&Profile{UserID: core.NewID(), Gender: gender}, at) {
			t.Errorf("rejected %q", gender)
		}
	}
	if me.Accepts(&Profile{UserID: core.NewID(), Gender: "man"}, at) {
		t.Error("accepted a gender not sought")
	}

	// No stated preference means no filter at all.
	open := &Profile{UserID: core.NewID()}
	if !open.Accepts(&Profile{UserID: core.NewID(), Gender: "man"}, at) {
		t.Error("an empty preference filtered someone out")
	}
}

func TestDistanceKM(t *testing.T) {
	tokyo := Location{Lat: 35.68, Lon: 139.69}
	osaka := Location{Lat: 34.69, Lon: 135.50}

	d := DistanceKM(tokyo, osaka)
	if math.Abs(d-400) > 25 {
		t.Errorf("Tokyo to Osaka = %.0fkm, want roughly 400", d)
	}
	if got := DistanceKM(tokyo, tokyo); got != 0 {
		t.Errorf("a place is %.2fkm from itself", got)
	}
	if !math.IsInf(DistanceKM(tokyo, Location{Label: "somewhere"}), 1) {
		t.Error("an unset location should be infinitely far")
	}
}

func TestLocationRound(t *testing.T) {
	// Fine coordinates are never stored: a profile says which city someone is
	// in, not which building.
	l := Location{Label: "Tokyo", Lat: 35.681236, Lon: 139.767125}.Round()
	if l.Lat != 35.68 || l.Lon != 139.77 {
		t.Errorf("Round() = %v, want 35.68, 139.77", l)
	}
	if l.Label != "Tokyo" {
		t.Error("Round dropped the label")
	}
}

func TestComplete(t *testing.T) {
	// The bar is a name and something written — the narrative is the profile.
	if (&Profile{DisplayName: "Kei"}).Complete() {
		t.Error("a profile with nothing written is not complete")
	}
	if !(&Profile{DisplayName: "Kei", Narrative: "I build runtimes."}).Complete() {
		t.Error("a name and a narrative should be enough")
	}
}
