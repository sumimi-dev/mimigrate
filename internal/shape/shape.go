// Package shape makes Sumimi's shape out of Umami's Parquet.
//
// **The shape is the promise**: the columns Sumimi's schema has, in its
// order, with its types. Two files come out of it — the same rows, once
// with Umami's ids and once with Sumimi's — and the difference is the only
// thing a customer has to choose between.
package shape

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"

	"github.com/sumimi-dev/mimigrate/internal/scripts"
)

// The files of one run.
type Files struct {
	// The events, in Umami's shape.
	Umami string
	// The sessions, in Umami's shape.
	Session string
	// The events, in Sumimi's shape, with Umami's ids.
	Shape string
	// The events, in Sumimi's shape, with Sumimi's ids.
	Rewrite string
}

// The script that makes the shape.
func Script(files Files, halves Halves) string {
	script := scripts.Shape
	script = strings.ReplaceAll(script, "{{shape_in}}", quote(files.Umami))
	script = strings.ReplaceAll(script, "{{session_in}}", quote(files.Session))
	script = strings.ReplaceAll(script, "{{shape_out}}", quote(files.Shape))
	script = strings.ReplaceAll(script, "{{rewrite_out}}", quote(files.Rewrite))
	script = strings.ReplaceAll(script, "{{event_hex}}", halves.Events)
	script = strings.ReplaceAll(script, "{{visit_hex}}", halves.Visits)
	return script
}

// A path, quoted for the SQL.
func quote(path string) string {
	return "'" + strings.ReplaceAll(path, "'", "''") + "'"
}

// The script that makes Plausible's shape.
//
// **The events and the revenue are two files** — Plausible keeps the revenue
// beside the event it belongs to, and ours keeps it in a table of its own.
func PlausibleScript(events, sites, eventsOut, revenueOut string, halves Halves) string {
	script := scripts.Plausible
	script = strings.ReplaceAll(script, "{{events}}", quote(events))
	script = strings.ReplaceAll(script, "{{sites}}", quote(sites))
	script = strings.ReplaceAll(script, "{{events_out}}", quote(eventsOut))
	script = strings.ReplaceAll(script, "{{revenue_out}}", quote(revenueOut))
	script = strings.ReplaceAll(script, "{{event_hex}}", halves.Events)
	script = strings.ReplaceAll(script, "{{visit_hex}}", halves.Visits)
	return script
}

// The instance half — the random bits that are the same in every id this
// instance mints.
//
// **It is 74 bits, laid out the way Sumimi lays out the instance half of an
// id** (bytes 0-9 of the uuid, with the version and the variant bits in
// their places) ⇒ ⇒ the ids the migration writes are the ids the product
// would have written itself.
//
// **There are two halves, not one** — the same random bits in two versions:
// the event ids are version 8, the visit ids are version 9, and the two can
// never be the same value.
//
// It is drawn once per instance and remembered; here it is drawn once per
// run, so the ids are not reproducible between runs. **Print it and keep it**:
// the instance half is what tells two instances' rows apart.
func NewHalves() (Halves, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return Halves{}, err
	}
	// 74 bits out of the 128 that were drawn.
	instance := new(big.Int).SetBytes(raw[:])
	instance.Rsh(instance, 128-74)

	// The layout: the low 48 bits, the version nibble, 8 bits, the variant
	// bits, 6 bits, 8 bits — and then the counter, which the SQL appends.
	low := new(big.Int).And(instance, big.NewInt(1<<48-1)).FillBytes(make([]byte, 8))
	half := make([]byte, 10)
	copy(half[0:6], low[2:8])
	half[7] = byte(new(big.Int).Rsh(instance, 52).Uint64() & 0xff)
	half[8] = 0x80 | byte(new(big.Int).Rsh(instance, 60).Uint64()&0x3f)
	half[9] = byte(new(big.Int).Rsh(instance, 66).Uint64() & 0xff)

	events := append([]byte{}, half...)
	events[6] = 0x80 | byte(new(big.Int).Rsh(instance, 48).Uint64()&0x0f)
	visits := append([]byte{}, half...)
	visits[6] = 0x90 | byte(new(big.Int).Rsh(instance, 48).Uint64()&0x0f)
	return Halves{
		Events: fmt.Sprintf("%x", events),
		Visits: fmt.Sprintf("%x", visits),
	}, nil
}

// The two halves of one instance.
type Halves struct {
	// The event ids' half — version 8.
	Events string
	// The visit ids' half — version 9.
	Visits string
}
