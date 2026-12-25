// Package identity owns accounts: who may sign in, and in what state.
//
// It knows nothing about what a person is like. That is profile's job. An
// account exists so there is something to attach a profile, reactions and
// messages to, and so it can be suspended without any of them being deleted.
package identity

import (
	"context"
	"time"

	"github.com/keix/did/internal/core"
)

// Status is where an account sits in its life.
type Status string

const (
	// StatusPending is registered but not yet verified. Such an account can
	// sign in and build a profile, but never appears in discovery.
	StatusPending Status = "pending"

	// StatusActive is a full participant.
	StatusActive Status = "active"

	// StatusSuspended is held by moderation. Sign-in is refused; existing
	// matches and messages stay where they are.
	StatusSuspended Status = "suspended"

	// StatusDeleted is a user who left. The row survives so that matches and
	// messages belonging to other people do not dangle, but it carries no
	// personal data; see Erase.
	StatusDeleted Status = "deleted"
)

// User is an account. Credentials live here and nowhere else.
type User struct {
	ID core.ID

	// Handle is the stable public name, unique and case-insensitive.
	Handle string

	// Email is private. It is the sign-in name and the only channel did can
	// reach someone through before a device is registered.
	Email string

	// Secret is the password verifier. Nil for accounts that authenticate
	// through an external provider only.
	Secret []byte

	Status Status

	CreatedAt time.Time
	UpdatedAt time.Time

	// LastSeenAt backs the "active recently" signal discovery leans on. Zero
	// until the first authenticated request.
	LastSeenAt time.Time
}

// Discoverable reports whether this account may be shown to other people at
// all. It is the coarsest of the gates; profile visibility is the finer one.
func (u *User) Discoverable() bool {
	return u.Status == StatusActive
}

// Erase strips the account of everything personal and marks it deleted. The
// identifier stays valid so that the other half of a match still resolves.
//
// TODO(identity): the photographs' objects live outside the database and are
// not removed by this or by the cascade -- docs/TODO.md
func (u *User) Erase(now time.Time) {
	u.Handle = "deleted-" + u.ID.String()
	u.Email = ""
	u.Secret = nil
	u.Status = StatusDeleted
	u.UpdatedAt = now
}

// Repository is persistence for accounts. Lookups that find nothing return
// core.ErrNotFound; a taken handle or email returns core.ErrConflict.
type Repository interface {
	Create(ctx context.Context, u *User) error
	Update(ctx context.Context, u *User) error

	Get(ctx context.Context, id core.ID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByHandle(ctx context.Context, handle string) (*User, error)

	// Touch records activity without rewriting the whole row.
	Touch(ctx context.Context, id core.ID, at time.Time) error
}
