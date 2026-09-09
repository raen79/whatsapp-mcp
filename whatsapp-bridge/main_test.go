package main

import "testing"

func TestUniqueMediaFilenameSeparatesSimultaneousMessages(t *testing.T) {
	first := uniqueMediaFilename("image_20260803_195714.jpg", "3AD258B7542734106312")
	second := uniqueMediaFilename("image_20260803_195714.jpg", "3AEFB5AC4D7292F5C443")

	if first != "image_20260803_195714_3AD258B7542734106312.jpg" {
		t.Fatalf("unexpected first filename: %s", first)
	}
	if second != "image_20260803_195714_3AEFB5AC4D7292F5C443.jpg" {
		t.Fatalf("unexpected second filename: %s", second)
	}
	if first == second {
		t.Fatal("simultaneous media messages must not share a local filename")
	}
}
