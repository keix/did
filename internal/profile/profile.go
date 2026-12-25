// Package profile owns what a person shows and what they are looking for.
//
// The design point of did is here. A conventional profile is a form: a set of
// enumerated fields that a filter can be run against, with a free-text box at
// the bottom that the matching logic ignores. did inverts that. Narrative is
// the canonical record of a person; the structured fields exist so that the
// service still works with no AI attached, not because they define anyone.
package profile

import (
	"context"
	"time"

	"github.com/keix/did/internal/core"
)

// Visibility is who may see a profile in discovery.
type Visibility string

const (
	// VisibilityPublic appears in discovery as normal.
	VisibilityPublic Visibility = "public"

	// VisibilityPaused is hidden from discovery while existing matches and
	// conversations continue untouched.
	VisibilityPaused Visibility = "paused"

	// VisibilityMatched is visible only to people already matched with.
	VisibilityMatched Visibility = "matched"
)

// Location is where someone is, coarsely.
//
// Lat and Lon are rounded by the service before they are stored — enough for
// a distance in kilometres, not enough to find a front door. Label is what
// other people actually read.
type Location struct {
	Label string
	Lat   float64
	Lon   float64
}

// Seeking is what a person wants, stated twice: once in their own words, and
// once as the handful of limits that have to hold whether or not an AI is
// reading the sentence.
type Seeking struct {
	// Narrative is the real answer, written in conversation with the client.
	Narrative string

	// The rest are hard limits. Discovery honours them without exception;
	// Intelligence may order and explain candidates inside them, never
	// outside. Zero means unconstrained.
	MinAge   int
	MaxAge   int
	WithinKM int
	Genders  []string
}

// Profile is one user's public face. The key is the user it belongs to: a
// user has exactly one profile, created lazily on first edit.
type Profile struct {
	UserID core.ID

	DisplayName string
	Pronouns    string

	// Gender is free text, not an enumeration. Discovery matches it against
	// Seeking.Genders by exact fold; Intelligence reads it as language.
	Gender string

	// Birthdate is a date, held at midnight UTC. Age is always derived, so a
	// profile cannot go stale on a birthday.
	//
	// TODO(identity): nothing enforces a minimum age on write, and the schema
	// cannot -- docs/TODO.md
	Birthdate time.Time

	Location Location

	// Narrative is the person, in their own words. It is the primary input to
	// semantic search and to compatibility work, and the only field whose
	// loss would make a profile meaningless.
	Narrative string

	// Facets are short key/value traits, either self-declared or distilled
	// from Narrative by Intelligence. They exist to make cheap filtering and
	// display possible; they are a summary of the narrative, never its
	// replacement, and dropping all of them must leave a working profile.
	Facets map[string]string

	Seeking    Seeking
	Visibility Visibility

	CreatedAt time.Time
	UpdatedAt time.Time
}

// Age in whole years at the given instant, read in UTC. Zero if no birthdate
// is recorded.
func (p *Profile) Age(at time.Time) int {
	if p.Birthdate.IsZero() {
		return 0
	}

	at = at.UTC()
	born := p.Birthdate.UTC()

	// Month and day, not day of the year: a leap year shifts every day after
	// February and would move a birthday by one.
	years := at.Year() - born.Year()
	if at.Month() < born.Month() || (at.Month() == born.Month() && at.Day() < born.Day()) {
		years--
	}

	if years < 0 {
		return 0
	}
	return years
}

// Complete reports whether there is enough here to show to another person. It
// is deliberately a low bar: a name and something written.
func (p *Profile) Complete() bool {
	return p.DisplayName != "" && p.Narrative != ""
}

// Accepts reports whether the candidate falls inside this profile's hard
// limits. It is the filter discovery applies before any ranking happens, and
// it is the whole of what did can decide without an AI provider.
func (p *Profile) Accepts(candidate *Profile, at time.Time) bool {
	if candidate.UserID == p.UserID {
		return false
	}

	s := p.Seeking
	if age := candidate.Age(at); age > 0 {
		if s.MinAge > 0 && age < s.MinAge {
			return false
		}
		if s.MaxAge > 0 && age > s.MaxAge {
			return false
		}
	}
	if s.WithinKM > 0 && DistanceKM(p.Location, candidate.Location) > float64(s.WithinKM) {
		return false
	}
	if len(s.Genders) > 0 && !containsFold(s.Genders, candidate.Gender) {
		return false
	}
	return true
}

// Repository is persistence for profiles.
type Repository interface {
	Upsert(ctx context.Context, p *Profile) error
	Get(ctx context.Context, userID core.ID) (*Profile, error)

	// List fetches many profiles at once, in the order asked for. Discovery
	// and messaging both need it to avoid a query per row.
	List(ctx context.Context, userIDs []core.ID) ([]*Profile, error)
}
