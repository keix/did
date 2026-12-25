// Package media owns photographs: the second thing a profile is made of, and
// the only part of did that refers to data it does not itself hold.
//
// The daemon never stores or serves bytes. A photo row is a reference to an
// object in storage plus the facts needed to show it and to moderate it. That
// boundary is what lets did stay stateless and what lets an operator put the
// objects wherever their deployment demands.
package media

import (
	"context"
	"time"

	"github.com/keix/did/internal/core"
)

// MaxPhotos is how many photographs one user may keep. It is a limit on the
// domain, not on storage: beyond a handful, extra pictures stop telling
// anyone anything new.
const MaxPhotos = 9

// State is where a photograph sits with respect to moderation.
type State string

const (
	// StatePending has been uploaded and is not shown to anyone but its
	// owner. New photographs start here, whether review is automatic,
	// manual, or immediate.
	StatePending State = "pending"

	// StateApproved may be shown.
	StateApproved State = "approved"

	// StateRejected failed review. The row stays so the same image is not
	// uploaded again into the same verdict; Reason is what the owner is told.
	StateRejected State = "rejected"
)

// Photo is one image belonging to one user.
//
// Photographs hang off the account rather than the profile, as an ordered
// set: Position 0 is the face discovery shows. Ordering is the user's, and it
// is the only ranking did applies to someone's own pictures.
type Photo struct {
	ID     core.ID
	UserID core.ID

	// Position within the owner's set, zero-based and gapless. Zero is the
	// primary photograph.
	Position int

	// Key locates the object in storage. did treats it as opaque: the
	// storage driver owns its shape.
	Key      string
	MIMEType string
	Width    int
	Height   int
	Size     int64

	// Digest is the SHA-256 of the bytes, hex. It makes a re-upload of the
	// same image recognisable — to skip storing it twice, and to carry a
	// rejection forward instead of re-reviewing it.
	Digest string

	State      State
	Reason     string
	ReviewedAt time.Time

	CreatedAt time.Time
}

// Visible reports whether this photograph may be shown to other people.
func (p *Photo) Visible() bool { return p.State == StateApproved }

// Primary reports whether this is the photograph discovery leads with.
func (p *Photo) Primary() bool { return p.Position == 0 }

// Approve and Reject are the two moves moderation makes. Whoever calls them —
// a reviewer, a rule, a model — the row records only the outcome.
func (p *Photo) Approve(at time.Time) {
	p.State = StateApproved
	p.Reason = ""
	p.ReviewedAt = at
}

func (p *Photo) Reject(reason string, at time.Time) {
	p.State = StateRejected
	p.Reason = reason
	p.ReviewedAt = at
}

// Validate checks a photograph before it is recorded.
func (p *Photo) Validate() error {
	switch {
	case p.UserID.IsZero():
		return core.ErrInvalid
	case p.Key == "":
		return core.ErrInvalid
	case p.Position < 0 || p.Position >= MaxPhotos:
		return core.ErrInvalid
	case p.Width <= 0 || p.Height <= 0:
		return core.ErrInvalid
	case !allowedType(p.MIMEType):
		return core.ErrInvalid
	}
	return nil
}

func allowedType(mime string) bool {
	switch mime {
	case "image/jpeg", "image/png", "image/webp", "image/avif":
		return true
	}
	return false
}

// Repository is persistence for photograph records.
type Repository interface {
	Create(ctx context.Context, p *Photo) error
	Update(ctx context.Context, p *Photo) error
	Delete(ctx context.Context, id core.ID) error

	Get(ctx context.Context, id core.ID) (*Photo, error)

	// ForUser lists one user's photographs in position order, whatever their
	// state. Only the owner is shown the ones that are not visible.
	ForUser(ctx context.Context, userID core.ID) ([]*Photo, error)

	// Primaries fetches the leading visible photograph for many users at
	// once, keyed by user. Discovery renders a page of candidates with it, so
	// it must not become a query per candidate.
	Primaries(ctx context.Context, userIDs []core.ID) (map[core.ID]*Photo, error)

	// Reorder rewrites positions for a user's set in the order given.
	Reorder(ctx context.Context, userID core.ID, ids []core.ID) error

	// Pending lists photographs awaiting review, oldest first.
	Pending(ctx context.Context, limit int) ([]*Photo, error)
}
