package matching

import (
	"context"
	"testing"
	"time"

	"github.com/keix/did/internal/core"
)

var now = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

func TestNewMatchCanonicalOrder(t *testing.T) {
	x, y := core.NewID(), core.NewID()

	first, err := NewMatch(x, y, now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewMatch(y, x, now)
	if err != nil {
		t.Fatal(err)
	}

	// Whichever way round the pair arrives, the stored pair is identical —
	// that is what makes the unique constraint sufficient.
	if first.UserAID != second.UserAID || first.UserBID != second.UserBID {
		t.Fatalf("pair not canonical: (%v, %v) vs (%v, %v)",
			first.UserAID, first.UserBID, second.UserAID, second.UserBID)
	}

	if _, err := NewMatch(x, x, now); err == nil {
		t.Error("a user may not match themselves")
	}
	if _, err := NewMatch(x, core.Zero, now); err == nil {
		t.Error("the zero id is not a user")
	}
}

func TestMatchSides(t *testing.T) {
	x, y, stranger := core.NewID(), core.NewID(), core.NewID()
	m, err := NewMatch(x, y, now)
	if err != nil {
		t.Fatal(err)
	}

	if !m.Includes(x) || !m.Includes(y) || m.Includes(stranger) {
		t.Error("Includes is wrong about who is in the match")
	}
	if m.Other(x) != y || m.Other(y) != x {
		t.Error("Other does not cross the match")
	}
	if !m.Other(stranger).IsZero() {
		t.Error("Other of a stranger should be the zero id")
	}

	if err := m.Close(stranger, now); err != core.ErrForbidden {
		t.Errorf("a stranger closed the match: %v", err)
	}
	if !m.Open() {
		t.Fatal("match closed by a stranger")
	}
	if err := m.Close(x, now); err != nil {
		t.Fatal(err)
	}
	if m.Open() || m.ClosedBy != x {
		t.Error("Close did not record who ended it")
	}
}

func TestRecord(t *testing.T) {
	ctx := context.Background()
	alice, bob := core.NewID(), core.NewID()
	reactions, matches := newStore()

	// A like on its own is not a match.
	m, err := Record(ctx, reactions, matches, &Reaction{
		FromUserID: alice, ToUserID: bob, Kind: KindLike,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if m != nil {
		t.Fatal("one like made a match")
	}

	// Returned, it is.
	m, err = Record(ctx, reactions, matches, &Reaction{
		FromUserID: bob, ToUserID: alice, Kind: KindLike,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if m == nil {
		t.Fatal("a mutual like made no match")
	}
	if !m.Includes(alice) || !m.Includes(bob) {
		t.Fatal("match is between the wrong people")
	}

	// Liking again must not mint a second one.
	again, err := Record(ctx, reactions, matches, &Reaction{
		FromUserID: alice, ToUserID: bob, Kind: KindLike,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if again == nil || again.ID != m.ID {
		t.Fatalf("repeat like produced %v, want the existing match", again)
	}
	if len(matches.rows) != 1 {
		t.Fatalf("%d matches stored, want 1", len(matches.rows))
	}
}

func TestRecordPass(t *testing.T) {
	ctx := context.Background()
	alice, bob := core.NewID(), core.NewID()
	reactions, matches := newStore()

	if _, err := Record(ctx, reactions, matches, &Reaction{
		FromUserID: alice, ToUserID: bob, Kind: KindLike,
	}, now); err != nil {
		t.Fatal(err)
	}

	// Bob passes: no match, and nothing told to Alice.
	m, err := Record(ctx, reactions, matches, &Reaction{
		FromUserID: bob, ToUserID: alice, Kind: KindPass,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if m != nil || len(matches.rows) != 0 {
		t.Fatal("a pass made a match")
	}

	// Bob changes his mind. The pair is the key, so this replaces the pass.
	m, err = Record(ctx, reactions, matches, &Reaction{
		FromUserID: bob, ToUserID: alice, Kind: KindLike,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	if m == nil {
		t.Fatal("a reconsidered pass did not become a match")
	}
	if len(reactions.rows) != 2 {
		t.Fatalf("%d reactions stored, want 2", len(reactions.rows))
	}
}

func TestReactionValidate(t *testing.T) {
	user, other := core.NewID(), core.NewID()

	for name, r := range map[string]*Reaction{
		"self":      {FromUserID: user, ToUserID: user, Kind: KindLike},
		"no from":   {ToUserID: other, Kind: KindLike},
		"no to":     {FromUserID: user, Kind: KindLike},
		"no kind":   {FromUserID: user, ToUserID: other},
		"bad kind":  {FromUserID: user, ToUserID: other, Kind: "maybe"},
		"pass note": {FromUserID: user, ToUserID: other, Kind: KindPass, Note: "hi"},
	} {
		if err := r.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}

	ok := &Reaction{FromUserID: user, ToUserID: other, Kind: KindLike, Note: "hi"}
	if err := ok.Validate(); err != nil {
		t.Errorf("a like with a note was rejected: %v", err)
	}
}

// Enough of the two repositories to exercise Record, held in maps.

type pair struct{ from, to core.ID }

type reactionStore struct{ rows map[pair]*Reaction }

type matchStore struct{ rows map[core.ID]*Match }

func newStore() (*reactionStore, *matchStore) {
	return &reactionStore{rows: map[pair]*Reaction{}}, &matchStore{rows: map[core.ID]*Match{}}
}

func (s *reactionStore) Put(_ context.Context, r *Reaction) error {
	copied := *r
	s.rows[pair{r.FromUserID, r.ToUserID}] = &copied
	return nil
}

func (s *reactionStore) Get(_ context.Context, from, to core.ID) (*Reaction, error) {
	r, ok := s.rows[pair{from, to}]
	if !ok {
		return nil, core.ErrNotFound
	}
	return r, nil
}

func (s *reactionStore) Reacted(context.Context, core.ID) ([]core.ID, error) { return nil, nil }

func (s *reactionStore) LikedBy(context.Context, core.ID, int) ([]*Reaction, error) {
	return nil, nil
}

func (s *reactionStore) DeleteAllFor(context.Context, core.ID) error { return nil }

func (s *matchStore) Create(_ context.Context, m *Match) error {
	for _, existing := range s.rows {
		if existing.UserAID == m.UserAID && existing.UserBID == m.UserBID {
			return core.ErrConflict
		}
	}
	s.rows[m.ID] = m
	return nil
}

func (s *matchStore) Update(_ context.Context, m *Match) error {
	if _, ok := s.rows[m.ID]; !ok {
		return core.ErrNotFound
	}
	s.rows[m.ID] = m
	return nil
}

func (s *matchStore) Get(_ context.Context, id core.ID) (*Match, error) {
	m, ok := s.rows[id]
	if !ok {
		return nil, core.ErrNotFound
	}
	return m, nil
}

func (s *matchStore) Between(_ context.Context, x, y core.ID) (*Match, error) {
	a, b := order(x, y)
	for _, m := range s.rows {
		if m.UserAID == a && m.UserBID == b {
			return m, nil
		}
	}
	return nil, core.ErrNotFound
}

func (s *matchStore) ForUser(context.Context, core.ID, core.ID, int) ([]*Match, error) {
	return nil, nil
}

var (
	_ Reactions = (*reactionStore)(nil)
	_ Matches   = (*matchStore)(nil)
)
