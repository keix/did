// Package core holds the few things every module shares: identifiers,
// sentinel errors, and the value types that cross module boundaries.
//
// Nothing in core knows about users, matches or messages. Modules depend on
// core; core depends on nobody. That is the whole rule.
package core

import (
	"crypto/rand"
	"database/sql/driver"
	"encoding/hex"
	"fmt"
	"time"
)

// ID is a UUIDv7: 48 bits of Unix milliseconds, then 74 bits of randomness.
//
// Because the timestamp leads, IDs sort by the moment they were created. A
// list of messages ordered by ID is in the order they were sent, and a cursor
// into that list is just an ID. No table in did carries a sequence column.
type ID [16]byte

// Zero is the unset ID. It is never generated.
var Zero ID

// NewID returns a fresh identifier stamped with the current time.
func NewID() ID {
	return newIDAt(time.Now())
}

func newIDAt(t time.Time) ID {
	var id ID

	ms := t.UnixMilli()
	id[0] = byte(ms >> 40)
	id[1] = byte(ms >> 32)
	id[2] = byte(ms >> 24)
	id[3] = byte(ms >> 16)
	id[4] = byte(ms >> 8)
	id[5] = byte(ms)

	if _, err := rand.Read(id[6:]); err != nil {
		panic("core: no entropy available: " + err.Error())
	}

	id[6] = id[6]&0x0f | 0x70 // version 7
	id[8] = id[8]&0x3f | 0x80 // variant 10

	return id
}

// ParseID reads the canonical 8-4-4-4-12 form, with or without the dashes.
func ParseID(s string) (ID, error) {
	var raw string
	switch len(s) {
	case 32:
		raw = s
	case 36:
		if s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
			return Zero, fmt.Errorf("core: malformed id %q", s)
		}
		raw = s[:8] + s[9:13] + s[14:18] + s[19:23] + s[24:]
	default:
		return Zero, fmt.Errorf("core: malformed id %q", s)
	}

	var id ID
	if _, err := hex.Decode(id[:], []byte(raw)); err != nil {
		return Zero, fmt.Errorf("core: malformed id %q", s)
	}
	return id, nil
}

// MustParseID is ParseID for constants and tests.
func MustParseID(s string) ID {
	id, err := ParseID(s)
	if err != nil {
		panic(err)
	}
	return id
}

func (id ID) IsZero() bool { return id == Zero }

// Time is the instant the ID was generated, to the millisecond.
func (id ID) Time() time.Time {
	ms := int64(id[0])<<40 | int64(id[1])<<32 | int64(id[2])<<24 |
		int64(id[3])<<16 | int64(id[4])<<8 | int64(id[5])
	return time.UnixMilli(ms).UTC()
}

func (id ID) String() string {
	var b [36]byte
	hex.Encode(b[0:8], id[0:4])
	b[8] = '-'
	hex.Encode(b[9:13], id[4:6])
	b[13] = '-'
	hex.Encode(b[14:18], id[6:8])
	b[18] = '-'
	hex.Encode(b[19:23], id[8:10])
	b[23] = '-'
	hex.Encode(b[24:36], id[10:16])
	return string(b[:])
}

func (id ID) MarshalText() ([]byte, error) {
	return []byte(id.String()), nil
}

func (id *ID) UnmarshalText(text []byte) error {
	parsed, err := ParseID(string(text))
	if err != nil {
		return err
	}
	*id = parsed
	return nil
}

// Value writes the ID as text so it lands in a PostgreSQL uuid column.
func (id ID) Value() (driver.Value, error) {
	if id.IsZero() {
		return nil, nil
	}
	return id.String(), nil
}

// Scan accepts whatever shape a driver hands back for a uuid: the canonical
// string, those same bytes, or the raw sixteen.
func (id *ID) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*id = Zero
		return nil
	case string:
		return id.UnmarshalText([]byte(v))
	case []byte:
		if len(v) == 16 {
			copy(id[:], v)
			return nil
		}
		return id.UnmarshalText(v)
	case [16]byte:
		*id = v
		return nil
	default:
		return fmt.Errorf("core: cannot scan %T into ID", src)
	}
}
