package local

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/keix/did/internal/core"
	"github.com/keix/did/internal/media"
)

// Where the handler happens to be mounted in these tests. The driver itself
// does not know or care; it reads the path it is given.
const prefix = "/media/"

func TestRoundTrip(t *testing.T) {
	ctx := context.Background()
	s := &Store{Root: t.TempDir(), BaseURL: "http://localhost:8080/media"}

	const key = "photos/01940000-0000-7000-8000-00000000000a/beef.jpg"
	if err := s.Put(ctx, key, "image/jpeg", strings.NewReader("not really a jpeg")); err != nil {
		t.Fatal(err)
	}

	url, err := s.URL(ctx, key, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := "http://localhost:8080/media/" + key; url != want {
		t.Errorf("URL = %q, want %q", url, want)
	}

	// Replacing an object is a write to the same key, not a second file.
	if err := s.Put(ctx, key, "image/jpeg", strings.NewReader("second")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(key)))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "second" {
		t.Errorf("object = %q, want %q", got, "second")
	}

	// The temporary file Put writes through must not be left behind.
	entries, err := os.ReadDir(filepath.Dir(filepath.Join(s.Root, filepath.FromSlash(key))))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("%d files in the object's directory, want 1", len(entries))
	}

	if err := s.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	// Deleting what is already gone is what the caller asked for.
	if err := s.Delete(ctx, key); err != nil {
		t.Errorf("second Delete: %v", err)
	}
}

func TestHandler(t *testing.T) {
	ctx := context.Background()
	s := &Store{Root: t.TempDir()}

	const key = "photos/u/beef.png"
	if err := s.Put(ctx, key, "image/png", strings.NewReader("bytes")); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.StripPrefix(prefix, s.Handler()))
	defer srv.Close()
	s.BaseURL = srv.URL + prefix

	url, err := s.URL(ctx, key, 0)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || string(body) != "bytes" {
		t.Fatalf("GET %s = %d %q", url, resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "image/png") {
		t.Errorf("Content-Type = %q, want image/png", ct)
	}

	// A directory is not an object, and neither is a key that is not there.
	for _, path := range []string{prefix + "photos/u", prefix + "photos/u/none.png", prefix} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, resp.StatusCode)
		}
	}
}

// Keys reach a driver from the database, so every entry point checks them
// before joining one onto Root.
func TestKeysThatEscape(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	s := &Store{Root: root}

	secret := filepath.Join(filepath.Dir(root), "secret")
	if err := os.WriteFile(secret, []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{
		"../secret",
		"photos/../../secret",
		"/etc/passwd",
		"photos//beef.jpg",
		"photos/./beef.jpg",
		"photos/beef.jpg/",
		`photos\beef.jpg`,
		"photos/\x00beef.jpg",
		"",
	} {
		if err := s.Put(ctx, key, "image/jpeg", strings.NewReader("x")); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("Put(%q) = %v, want ErrInvalid", key, err)
		}
		if _, err := s.URL(ctx, key, 0); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("URL(%q) = %v, want ErrInvalid", key, err)
		}
		if err := s.Delete(ctx, key); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("Delete(%q) = %v, want ErrInvalid", key, err)
		}
	}

	if got, err := os.ReadFile(secret); err != nil || string(got) != "private" {
		t.Fatalf("the file outside the root was touched: %q, %v", got, err)
	}
}

func TestUploadUnsupported(t *testing.T) {
	// The caller is meant to notice this and hand the bytes to did instead,
	// so it has to be a sentinel rather than a bare error.
	_, err := (&Store{Root: t.TempDir()}).Upload(context.Background(), "photos/u/a.jpg", "image/jpeg", 0)
	if !errors.Is(err, media.ErrUnsupported) {
		t.Errorf("Upload = %v, want ErrUnsupported", err)
	}
}

func TestNoRoot(t *testing.T) {
	err := (&Store{}).Put(context.Background(), "photos/u/a.jpg", "image/jpeg", strings.NewReader("x"))
	if !errors.Is(err, core.ErrInvalid) {
		t.Errorf("Put with no root = %v, want ErrInvalid", err)
	}
}
