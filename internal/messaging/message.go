// Package messaging owns conversations. A conversation is not a thing in its
// own right here — it is the messages belonging to one match, which is why
// there is no Conversation type to keep in step with Match.
package messaging

import (
	"context"
	"time"

	"github.com/keix/did/internal/core"
)

// Message is one thing said inside a match.
//
// Messages are ordered by ID. Because an ID carries the millisecond it was
// minted (see core.ID), that order is the order they were sent, and a page
// cursor is just the last ID of the previous page. Sent time is kept as a
// field anyway: it is what gets displayed, and it can be corrected.
type Message struct {
	ID       core.ID
	MatchID  core.ID
	SenderID core.ID

	Body   string
	SentAt time.Time

	// ReadAt is when the other participant read it. Zero while unread.
	ReadAt time.Time

	// RedactedAt marks a message withdrawn by its sender or by moderation.
	// The row stays and Body is cleared — a conversation with holes in it is
	// honest, a conversation with renumbered history is not.
	RedactedAt time.Time
}

// MaxBodyLen is the longest message did will store. Clients may be stricter.
const MaxBodyLen = 4000

// Validate checks a message before it is sent.
func (m *Message) Validate() error {
	switch {
	case m.MatchID.IsZero() || m.SenderID.IsZero():
		return core.ErrInvalid
	case m.Body == "":
		return core.ErrInvalid
	case len(m.Body) > MaxBodyLen:
		return core.ErrInvalid
	}
	return nil
}

func (m *Message) Redacted() bool { return !m.RedactedAt.IsZero() }

// Redact clears the body and marks the time.
func (m *Message) Redact(at time.Time) {
	m.Body = ""
	m.RedactedAt = at
}

// Repository is persistence for messages.
type Repository interface {
	Create(ctx context.Context, m *Message) error
	Update(ctx context.Context, m *Message) error

	Get(ctx context.Context, id core.ID) (*Message, error)

	// History returns a page of a match's messages, newest first. The cursor
	// is the oldest ID already seen; zero starts at the newest.
	History(ctx context.Context, matchID core.ID, before core.ID, limit int) ([]*Message, error)

	// MarkRead marks everything in the match up to and including a message as
	// read, except the reader's own, and reports how many changed.
	MarkRead(ctx context.Context, matchID, readerID, upTo core.ID, at time.Time) (int, error)

	// Unread counts what is waiting for a user in one match.
	Unread(ctx context.Context, matchID, readerID core.ID) (int, error)
}

// Send writes a message into a match after checking that the sender belongs
// there and that the match is still open. Membership is passed in rather than
// looked up so that messaging does not depend on matching: the server layer
// resolves the match and hands down the answer.
func Send(ctx context.Context, repo Repository, m *Message, member Membership, now time.Time) error {
	if err := m.Validate(); err != nil {
		return err
	}
	if !member.Includes(m.SenderID) {
		return core.ErrForbidden
	}
	if !member.Open() {
		return core.ErrForbidden
	}

	m.ID = core.NewID()
	m.SentAt = now
	return repo.Create(ctx, m)
}

// Membership is the part of a match that messaging needs to know: who is in
// it, and whether it is still open. matching.Match satisfies it.
type Membership interface {
	Includes(userID core.ID) bool
	Open() bool
}
