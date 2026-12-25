// Package local keeps media objects in a directory.
//
// It is the default driver, and the reason `did serve` is one command: an
// instance with no object storage configured still runs. It is deliberately
// the simplest thing that satisfies media.Store, so that the interface can be
// exercised end to end before an S3 driver exists.
//
// It is not a deployment target. URLs it hands out are neither signed nor
// expiring — anyone who knows a key can read the object — so it is for
// development and single-host trials, and a real driver replaces it without
// anything above media.Store noticing.
//
// TODO(media): this driver is not a deployment target; an S3 driver belongs
// beside it, and the standard library is enough to sign for one -- docs/TODO.md
package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/keix/did/internal/core"
	"github.com/keix/did/internal/media"
)

// Store is a directory of objects.
type Store struct {
	// Root is the directory objects live under. Created on first write.
	Root string

	// BaseURL is what URL prefixes its keys with — the public address of the
	// mounted Handler, such as "http://localhost:8080/media". Relative URLs
	// are returned if it is empty, which is enough for a test.
	BaseURL string
}

var _ media.Store = (*Store)(nil)

// Upload is not supported. Letting a client write straight into storage needs
// a signed, expiring URL, which this driver does not mint; the caller should
// hand the bytes to did and let it call Put.
func (s *Store) Upload(_ context.Context, _, _ string, _ time.Duration) (string, error) {
	return "", fmt.Errorf("%w: local has no signed uploads", media.ErrUnsupported)
}

// URL is where the object can be read. The ttl is ignored: these URLs do not
// expire, which is the main reason this driver is not for deployment.
func (s *Store) URL(_ context.Context, key string, _ time.Duration) (string, error) {
	if err := media.ValidKey(key); err != nil {
		return "", err
	}
	return strings.TrimSuffix(s.BaseURL, "/") + "/" + key, nil
}

// Put writes the object, replacing any object already under that key.
func (s *Store) Put(_ context.Context, key, _ string, r io.Reader) error {
	name, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}

	// TODO(media): this copy is unbounded; the ceiling belongs where the bytes
	// enter the process, with a defensive limit here -- docs/TODO.md

	// Write beside the target and rename, so a reader never sees half an
	// object and a failed write leaves the previous one intact.
	tmp, err := os.CreateTemp(filepath.Dir(name), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := io.Copy(tmp, r); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}

// Delete removes the object. A key that is not there is not an error: the
// caller wanted it gone, and it is.
func (s *Store) Delete(_ context.Context, key string) error {
	name, err := s.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Handler serves the objects, read-only. It takes the request path as the
// key, so it is mounted behind http.StripPrefix and does not care what the
// prefix is. A driver that hands out URLs into the process it is part of is
// the one thing here a real driver will not do.
func (s *Store) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/")

		name, err := s.path(key)
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		// ServeFile would happily list a directory and resolve its own
		// relative paths; the file is opened directly to avoid both.
		f, err := os.Open(name)
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		defer f.Close()

		info, err := f.Stat()
		if err != nil || info.IsDir() {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		http.ServeContent(w, r, filepath.Base(name), info.ModTime(), f)
	})
}

// path turns a validated key into a filesystem path under Root.
func (s *Store) path(key string) (string, error) {
	if err := media.ValidKey(key); err != nil {
		return "", err
	}
	if s.Root == "" {
		return "", fmt.Errorf("%w: local store has no root", core.ErrInvalid)
	}

	// ValidKey has already refused anything that could climb out, so this is
	// a second line rather than the first: an absolute Root and a relative,
	// cleaned key cannot leave the tree.
	return filepath.Join(s.Root, filepath.FromSlash(key)), nil
}
