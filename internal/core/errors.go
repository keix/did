package core

import "errors"

// The errors every repository and service speaks. Storage drivers translate
// their own failures into these; the transport layer translates these into
// status codes. Nothing in between has to know either side.
var (
	// ErrNotFound is a lookup that matched nothing.
	ErrNotFound = errors.New("not found")

	// ErrConflict is a write that would break a uniqueness rule: a handle
	// already taken, a match already recorded.
	ErrConflict = errors.New("conflict")

	// ErrInvalid is input a module rejected on its own terms, before any
	// storage was touched.
	ErrInvalid = errors.New("invalid")

	// ErrForbidden is a caller acting outside a relationship they are part
	// of: writing into someone else's match, reading a hidden profile.
	ErrForbidden = errors.New("forbidden")
)
