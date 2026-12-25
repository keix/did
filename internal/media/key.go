package media

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/keix/did/internal/core"
)

// ErrUnsupported is a Store declining something it cannot do. A driver meant
// for development need not implement direct client uploads, for instance; the
// caller falls back to handing the bytes to did instead.
var ErrUnsupported = errors.New("unsupported by this store")

// MaxKeyLen is the longest storage key did will accept. S3 allows a kilobyte;
// a filesystem is the stricter of the two.
const MaxKeyLen = 512

// ValidKey reports whether a key is one did is willing to hand to a driver.
//
// Keys arrive from the database, which is to say from whatever wrote them, so
// every driver checks before joining one onto a filesystem root or a bucket
// URL. The rules are narrow on purpose: anything that could climb out of a
// directory or mean two different things on two systems is refused rather
// than quietly repaired.
func ValidKey(key string) error {
	switch {
	case key == "":
		return fmt.Errorf("%w: empty storage key", core.ErrInvalid)
	case len(key) > MaxKeyLen:
		return fmt.Errorf("%w: storage key over %d bytes", core.ErrInvalid, MaxKeyLen)
	case strings.HasPrefix(key, "/"):
		return fmt.Errorf("%w: storage key %q is not relative", core.ErrInvalid, key)
	case strings.Contains(key, `\`):
		return fmt.Errorf("%w: storage key %q contains a backslash", core.ErrInvalid, key)
	case path.Clean(key) != key:
		// One comparison covering ".", "//" and a trailing slash, and any ".."
		// that still has something to climb past.
		return fmt.Errorf("%w: storage key %q is not in canonical form", core.ErrInvalid, key)
	case key == ".." || strings.HasPrefix(key, "../"):
		// A leading ".." survives Clean, so it has to be refused by name.
		return fmt.Errorf("%w: storage key %q leaves the root", core.ErrInvalid, key)
	}

	for _, r := range key {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("%w: storage key %q contains a control character", core.ErrInvalid, key)
		}
	}
	return nil
}
