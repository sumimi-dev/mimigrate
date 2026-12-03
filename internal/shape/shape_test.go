package shape

import (
	"encoding/hex"
	"strings"
	"testing"
)

// The instance half has to be the one Sumimi lays out — the version nibble
// and the variant bits are in their places, and the rest is random.
//
// **The ids the migration writes are the ids the product would have written
/// itself**, so a customer can tell the imported rows from the rows the
// instance writes.
func TestTheInstanceHalvesAreSumimisLayout(t *testing.T) {
	halves, err := NewHalves()
	if err != nil {
		t.Fatal(err)
	}
	for _, half := range []struct {
		name    string
		hex     string
		version byte
	}{
		{"the event ids", halves.Events, 8},
		{"the visit ids", halves.Visits, 9},
	} {
		if len(half.hex) != 20 {
			t.Fatalf("%s: the instance half should be ten bytes, got %d characters", half.name, len(half.hex))
		}
		bytes, err := hex.DecodeString(half.hex)
		if err != nil {
			t.Fatal(err)
		}
		// The version nibble names the layout: 8 for the event ids, 9 for
		// the visit ids — the two can never be the same value.
		if version := bytes[6] >> 4; version != half.version {
			t.Errorf("%s: the version nibble should be %d, got %d", half.name, half.version, version)
		}
		// The variant bits are 0b10, in the two top bits of byte 8.
		if variant := bytes[8] >> 6; variant != 2 {
			t.Errorf("%s: the variant bits should be 0b10, got %b", half.name, variant)
		}
		// The two halves are the same instance — only the version differs
		// (the version is in the high nibble of byte 6).
		if halves.Events[:12] != halves.Visits[:12] || halves.Events[14:] != halves.Visits[14:] {
			t.Error("the two halves should carry the same instance")
		}
	}

	// Two instances are two instances.
	other, err := NewHalves()
	if err != nil {
		t.Fatal(err)
	}
	if other.Events == halves.Events {
		t.Error("two instance halves should not be the same")
	}
}

// The script has to say where the files are — and nothing else.
func TestTheScriptNamesEveryFile(t *testing.T) {
	files := Files{
		Umami:   "/tmp/out/website_event.parquet",
		Session: "/tmp/out/session.parquet",
		Shape:   "/tmp/out/website_event-shape.parquet",
		Rewrite: "/tmp/out/website_event-rewrite.parquet",
	}
	halves, err := NewHalves()
	if err != nil {
		t.Fatal(err)
	}
	script := Script(files, halves)
	for _, path := range []string{files.Umami, files.Session, files.Shape, files.Rewrite} {
		if !strings.Contains(script, path) {
			t.Errorf("the script does not name %s", path)
		}
	}
	if !strings.Contains(script, halves.Events) || !strings.Contains(script, halves.Visits) {
		t.Error("the script does not carry the instance halves")
	}
	if strings.Contains(script, "{{") {
		t.Error("the script still has a placeholder in it")
	}
}
