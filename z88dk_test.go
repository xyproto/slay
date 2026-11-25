package slay

import (
	"os"
	"path/filepath"
	"testing"
)

func TestZ88DKIncludeTarget(t *testing.T) {
	tests := []struct{ line, want string }{
		{"#include <arch/zx.h>", "zx"},
		{`#include "spectrum.h"`, "zx"},
		{"#include <arch/zx/spectrum.h>", "zx"},
		{"#include <stdio.h>", ""},
		{"#include <c64.h>", ""},
	}
	for _, tt := range tests {
		if got := z88dkIncludeTarget(tt.line); got != tt.want {
			t.Errorf("z88dkIncludeTarget(%q) = %q, want %q", tt.line, got, tt.want)
		}
	}
}

func TestMakefileZ88DKTarget(t *testing.T) {
	if got := makefileZ88DKTarget("all:\n\tzcc +zx -create-app -o hello hello.c\n"); got != "zx" {
		t.Errorf("makefileZ88DKTarget = %q, want zx", got)
	}
	if got := makefileZ88DKTarget("all:\n\tcl65 -t c64 -o hello.prg hello.c\n"); got != "" {
		t.Errorf("makefileZ88DKTarget = %q, want an empty string", got)
	}
}

func TestIsC64Tape(t *testing.T) {
	dir := t.TempDir()
	c64 := filepath.Join(dir, "c64.tap")
	zx := filepath.Join(dir, "zx.tap")
	if err := os.WriteFile(c64, []byte("C64-TAPE-RAW\x01\x00\x00\x00"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zx, []byte{0x13, 0x00, 0x00, 0x00, 'h', 'e', 'l', 'l', 'o', ' ', ' ', ' ', ' ', ' '}, 0o644); err != nil {
		t.Fatal(err)
	}
	if !isC64Tape(c64) {
		t.Error("isC64Tape did not recognize a C64 tape")
	}
	if isC64Tape(zx) {
		t.Error("isC64Tape took a ZX Spectrum tape for a C64 tape")
	}
}
