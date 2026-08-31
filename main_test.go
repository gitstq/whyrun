package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	var out, errb bytes.Buffer
	code := run([]string{"version"}, &out, &errb)
	if code != exitOK || !strings.Contains(out.String(), "whyrun") {
		t.Fatalf("code=%d out=%q err=%q", code, out.String(), errb.String())
	}
}

func TestHelp(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"help"}, &out, &errb); code != exitOK || !strings.Contains(out.String(), "Usage") {
		t.Fatalf("help code=%d", code)
	}
}

func TestNoArgsIsUsageError(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(nil, &out, &errb); code != exitUsage {
		t.Fatalf("expected usage exit code, got %d", code)
	}
}

func TestUnknownCommand(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"frobnicate"}, &out, &errb); code != exitUsage {
		t.Fatalf("expected usage exit code, got %d", code)
	}
}

func TestPortValidation(t *testing.T) {
	cases := [][]string{
		{"port"},
		{"port", "99999"},
		{"port", "abc"},
		{"port", "80", "extra"},
	}
	for _, args := range cases {
		var out, errb bytes.Buffer
		if code := run(args, &out, &errb); code != exitUsage {
			t.Fatalf("args %v expected exitUsage, got %d (%s)", args, code, errb.String())
		}
	}
}

func TestNormalizeArgs(t *testing.T) {
	got := normalizeArgs([]string{"18080", "--json"})
	if len(got) != 2 || got[0] != "--json" || got[1] != "18080" {
		t.Fatalf("bool flag reorder failed: %v", got)
	}
	got = normalizeArgs([]string{"4469", "--depth", "3"})
	if len(got) != 3 || got[0] != "--depth" || got[1] != "3" || got[2] != "4469" {
		t.Fatalf("value flag reorder failed: %v", got)
	}
	got = normalizeArgs([]string{"--proto=tcp", "80"})
	if len(got) != 2 || got[0] != "--proto=tcp" || got[1] != "80" {
		t.Fatalf("equals flag failed: %v", got)
	}
}
