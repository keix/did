// Package matching owns the two facts that turn discovery into a
// relationship: what one person decided about another, and whether that
// decision was returned.
//
// Reactions are asserted by people. Matches are derived from reactions and
// are never written directly — Record is the only way one comes into being.
package matching

import (
	"context"
	"time"

	"github.com/keix/did/internal/core"
)

// Kind is what someone decided about a candidate.
type Kind string

const (
	// KindLike is interest. Two of them facing each other make a match.
	KindLike Kind = "like"

	// KindPass is disinterest. It removes the candidate from discovery
	// without telling them anything.
	KindPass Kind = "pass"
)

func (k Kind) Valid() bool { return k == KindLike || k == KindPass }

// Reaction is one person's standing decision about another.
//
// It has no identifier of its own: the pair is the key, so a reaction is a
// fact about (from, to) and the latest one wins. Someone who passed and comes
// back later can like instead, and nothing anywhere needs to reconcile two
// rows. Note is what they wrote alongside a like, if the service allows it;
// it is delivered only once the like is returned.
type Reaction struct {
	FromUserID core.ID
	ToUserID   core.ID
	Kind       Kind
	Note       string
	CreatedAt  time.Time
}

// Validate checks the reaction on its own terms, before storage.
func (r *Reaction) Validate() error {
	switch {
	case r.FromUserID.IsZero() || r.ToUserID.IsZero():
		return core.ErrInvalid
	case r.FromUserID == r.ToUserID:
		return core.ErrInvalid
	case !r.Kind.Valid():
		return core.ErrInvalid
	case r.Kind == KindPass && r.Note != "":
		return core.ErrInvalid
	}
	return nil
}

// Reactions is persistence for decisions.
type Reactions interface {
	// Put writes the reaction, replacing any earlier one for the same pair.
	Put(ctx context.Context, r *Reaction) error

	// Get returns the standing reaction for a pair, or core.ErrNotFound.
	Get(ctx context.Context, fromUserID, toUserID core.ID) (*Reaction, error)

	// Reacted is the set of users this user has already decided about. It is
	// what discovery subtracts from its candidates, so it has to be cheap.
	Reacted(ctx context.Context, fromUserID core.ID) ([]core.ID, error)

	// LikedBy lists people who have liked this user and have not been
	// answered yet, newest first.
	LikedBy(ctx context.Context, toUserID core.ID, limit int) ([]*Reaction, error)

	// DeleteAllFor removes every reaction a user is on either side of. Part
	// of erasing an account.
	DeleteAllFor(ctx context.Context, userID core.ID) error
}
