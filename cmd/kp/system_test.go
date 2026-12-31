package main

import (
	"bytes"
	"slices"
	"testing"
)

func TestUTF16LE(t *testing.T) {
	// "a", "α" and a character outside the basic multilingual plane.
	want := []byte{0xff, 0xfe, 'a', 0, 0xb1, 0x03, 0x3d, 0xd8, 0x00, 0xde}
	if got := utf16LE("aα😀"); !bytes.Equal(got, want) {
		t.Fatalf("% x", got)
	}
}

func TestCommands(t *testing.T) {
	for _, goos := range []string{"darwin", "linux", "windows"} {
		if len(clipboardCommands(goos, false)) == 0 || !slices.Contains(openCommand(goos, "u"), "u") {
			t.Error(goos)
		}
	}
	if clipboardCommands("linux", true)[0][0] != "wl-copy" {
		t.Error("wl-copy comes first on Wayland")
	}
}
