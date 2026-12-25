package matching

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/keix/did/internal/core"
)

// Match is a mutual like, and nothing more. It is derived state: it exists
// exactly when two reactions of KindLike face each other.
//
// The pair is stored in canonical order, UserAID < UserBID by raw identifier,
// so that one unique constraint is enough to make a duplicate match
// impossible in the database rather than only in the service. Which side is
// which carries no meaning — use Other and Includes, never the field names.
type Match struct {
	ID        core.ID
	UserAID   core.ID
	UserBID   core.ID
	MatchedAt time.Time

	// Closed records an unmatch. The row stays: the conversation has to stop
	// resolving, but deleting it would silently rewrite the other person's
	// history. ClosedBy is who ended it, zero while open.
	ClosedAt time.Time
	ClosedBy core.ID
}

// NewMatch pairs two users, putting them in canonical order.
func NewMatch(x, y core.ID, at time.Time) (*Match, error) {
	if x.IsZero() || y.IsZero() || x == y {
		return nil, core.ErrInvalid
	}

	a, b := order(x, y)
	return &Match{
		ID:        core.NewID(),
		UserAID:   a,
		UserBID:   b,
		MatchedAt: at,
	}, nil
}

func order(x, y core.ID) (a, b core.ID) {
	if bytes.Compare(x[:], y[:]) > 0 {
		return y, x
	}
	return x, y
}

// Includes reports whether the user is one of the two.
func (m *Match) Includes(userID core.ID) bool {
	return userID == m.UserAID || userID == m.UserBID
}

// Other returns the user on the far side. Zero if the given user is not part
// of this match, which is a programming error worth noticing.
func (m *Match) Other(userID core.ID) core.ID {
	switch userID {
	case m.UserAID:
		return m.UserBID
	case m.UserBID:
		return m.UserAID
	default:
		return core.Zero
	}
}

// Open reports whether the match still carries a conversation.
func (m *Match) Open() bool { return m.ClosedAt.IsZero() }

// Close ends the match on behalf of one of its participants.
func (m *Match) Close(by core.ID, at time.Time) error {
	if !m.Includes(by) {
		return core.ErrForbidden
	}
	if !m.Open() {
		return nil
	}
	m.ClosedAt = at
	m.ClosedBy = by
	return nil
}

// Matches is persistence for mutual likes.
type Matches interface {
	Create(ctx context.Context, m *Match) error
	Update(ctx context.Context, m *Match) error

	Get(ctx context.Context, id core.ID) (*Match, error)

	// Between returns the match for a pair in either order, or
	// core.ErrNotFound. Closed matches are returned too; callers decide.
	Between(ctx context.Context, x, y core.ID) (*Match, error)

	// ForUser lists a user's open matches, newest first. The cursor is the
	// ID of the last match of the previous page; zero starts at the top.
	ForUser(ctx context.Context, userID core.ID, after core.ID, limit int) ([]*Match, error)
}

// Record stores a reaction and reports the match it completed, if any. This
// is the only path by which a Match is created.
//
// Both writes are the caller's transaction to own: a Reactions and a Matches
// backed by the same connection make this atomic, and the uniqueness rule on
// the pair makes a lost race a conflict rather than a duplicate.
//
// TODO(storage): no driver implements these interfaces yet; whichever does
// has to be able to yield both from one transaction -- docs/TODO.md
func Record(ctx context.Context, reactions Reactions, matches Matches, r *Reaction, now time.Time) (*Match, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}

	r.CreatedAt = now
	if err := reactions.Put(ctx, r); err != nil {
		return nil, err
	}
	if r.Kind != KindLike {
		return nil, nil
	}

	// A match needs the like returned. Anything else — a pass, or nothing at
	// all yet — leaves the reaction standing on its own.
	back, err := reactions.Get(ctx, r.ToUserID, r.FromUserID)
	if err != nil {
		if errors.Is(err, core.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if back.Kind != KindLike {
		return nil, nil
	}

	// Already matched: a repeated like must not mint a second one.
	if existing, err := matches.Between(ctx, r.FromUserID, r.ToUserID); err == nil {
		return existing, nil
	} else if !errors.Is(err, core.ErrNotFound) {
		return nil, err
	}

	m, err := NewMatch(r.FromUserID, r.ToUserID, now)
	if err != nil {
		return nil, err
	}
	if err := matches.Create(ctx, m); err != nil {
		return nil, err
	}
	return m, nil
}
