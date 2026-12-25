package core

import (
	"sort"
	"testing"
	"time"
)

func TestIDRoundTrip(t *testing.T) {
	id := NewID()

	parsed, err := ParseID(id.String())
	if err != nil {
		t.Fatalf("ParseID(%q): %v", id, err)
	}
	if parsed != id {
		t.Fatalf("round trip: got %v, want %v", parsed, id)
	}

	// The dashless form is accepted too; drivers hand back both.
	s := id.String()
	dashless := s[:8] + s[9:13] + s[14:18] + s[19:23] + s[24:]
	if parsed, err = ParseID(dashless); err != nil || parsed != id {
		t.Fatalf("ParseID(%q) = %v, %v", dashless, parsed, err)
	}
}

func TestIDVersionAndVariant(t *testing.T) {
	id := NewID()
	if v := id[6] >> 4; v != 7 {
		t.Errorf("version = %d, want 7", v)
	}
	if v := id[8] >> 6; v != 2 {
		t.Errorf("variant = %b, want 10", v)
	}
}

// IDs are used directly as pagination cursors, which only holds if they sort
// by the moment they were created.
func TestIDSortsByTime(t *testing.T) {
	base := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

	var ids []string
	for i := range 64 {
		ids = append(ids, newIDAt(base.Add(time.Duration(i)*time.Millisecond)).String())
	}

	if !sort.StringsAreSorted(ids) {
		t.Error("IDs minted in time order do not sort lexically")
	}
}

func TestIDTime(t *testing.T) {
	want := time.Date(2026, 12, 26, 9, 30, 0, 0, time.UTC)
	if got := newIDAt(want).Time(); !got.Equal(want) {
		t.Errorf("Time() = %v, want %v", got, want)
	}
}

func TestIDScan(t *testing.T) {
	id := NewID()
	raw := [16]byte(id)

	for name, src := range map[string]any{
		"string": id.String(),
		"text":   []byte(id.String()),
		"bytes":  raw[:],
		"array":  raw,
	} {
		var got ID
		if err := got.Scan(src); err != nil {
			t.Errorf("Scan(%s): %v", name, err)
			continue
		}
		if got != id {
			t.Errorf("Scan(%s) = %v, want %v", name, got, id)
		}
	}

	var got ID
	if err := got.Scan(nil); err != nil || !got.IsZero() {
		t.Errorf("Scan(nil) = %v, %v", got, err)
	}
	if err := got.Scan(42); err == nil {
		t.Error("Scan(int) should fail")
	}
}

func TestZeroIDIsNull(t *testing.T) {
	v, err := Zero.Value()
	if err != nil || v != nil {
		t.Errorf("Zero.Value() = %v, %v; want nil, nil", v, err)
	}
}
