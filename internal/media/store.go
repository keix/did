package media

import (
	"context"
	"io"
	"time"
)

// Store is object storage for the bytes a Photo refers to.
//
// did does not proxy images. Clients upload and fetch against the storage
// provider directly, through URLs this interface hands out, so that neither
// the daemon's memory nor its bandwidth scales with how many photographs the
// service holds. A local-filesystem driver for development and an S3-shaped
// driver for deployment both satisfy it.
// TODO(media): Upload returning only a URL assumes a plain signed PUT; a POST
// policy would need headers or form fields back. Settle the shape against a
// second driver before calling it final -- docs/TODO.md
type Store interface {
	// Upload returns a URL the client may PUT the given content type to, and
	// the key the object will have. The URL expires.
	Upload(ctx context.Context, key, mimeType string, ttl time.Duration) (string, error)

	// URL returns a URL the object may be read from, expiring. Access is
	// granted per request rather than by making the object public, so that
	// revoking a photograph actually revokes it.
	URL(ctx context.Context, key string, ttl time.Duration) (string, error)

	// Put writes bytes directly. Used by drivers and tooling that do not have
	// a client in the loop; the ordinary upload path does not touch it.
	Put(ctx context.Context, key, mimeType string, r io.Reader) error

	Delete(ctx context.Context, key string) error
}
