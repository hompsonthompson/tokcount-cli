package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		r    rune
		want Class
	}{
		{' ', ClassSpace},
		{'\t', ClassSpace},
		{'\n', ClassSpace},
		{'a', ClassWord},
		{'Z', ClassWord},
		{'4', ClassWord},
		{'_', ClassWord},
		{'-', ClassPunct},
		{0xE9, ClassPunct},
		{0x6F22, ClassWide},
		{0xD55C, ClassWide},
	}
	for _, tc := range cases {
		if got := Classify(tc.r); got != tc.want {
			t.Errorf("Classify(%q) = %d, want %d", tc.r, got, tc.want)
		}
	}
}

func TestCountASCII(t *testing.T) {
	stats := Count("a.txt", []byte("hello world\nsecond line\n"))
	if stats.Bytes != 24 || stats.Runes != 24 || stats.Lines != 2 {
		t.Fatalf("shape = %+v", stats)
	}
	if stats.Tokens != 5 {
		t.Fatalf("tokens = %d, want 5", stats.Tokens)
	}
	if stats.BytesPerTok != 4.8 {
		t.Fatalf("bytes per token = %v, want 4.8", stats.BytesPerTok)
	}
}

func TestCountEmpty(t *testing.T) {
	stats := Count("empty.txt", nil)
	if stats.Bytes != 0 || stats.Runes != 0 || stats.Lines != 0 || stats.Tokens != 0 {
		t.Fatalf("empty stats = %+v", stats)
	}
}

func TestCountNoTrailingNewline(t *testing.T) {
	stats := Count("one.txt", []byte("abc"))
	if stats.Lines != 1 {
		t.Fatalf("lines = %d, want 1", stats.Lines)
	}
	if stats.Tokens != 1 {
		t.Fatalf("tokens = %d, want 1", stats.Tokens)
	}
}

func TestCountMixed(t *testing.T) {
	stats := Count("mixed.txt", []byte("\u6f22\u5b57\xff"))
	if stats.Tokens != 4 {
		t.Fatalf("tokens = %d, want 4", stats.Tokens)
	}
}

func TestTotal(t *testing.T) {
	files := []Stats{
		{Path: "a", Bytes: 10, Runes: 10, Lines: 1, Tokens: 2},
		{Path: "b", Bytes: 20, Runes: 20, Lines: 2, Tokens: 4},
	}
	total := Total(files)
	if total.Bytes != 30 || total.Lines != 3 || total.Tokens != 6 {
		t.Fatalf("total = %+v", total)
	}
	if total.BytesPerTok != 5 {
		t.Fatalf("bytes per token = %v, want 5", total.BytesPerTok)
	}
}

func TestRunJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), []byte("hello world\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if err := run([]string{"-json", dir}, &out, &errOut); err != nil {
		t.Fatalf("run: %v", err)
	}
	var rep report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(rep.Files) != 1 {
		t.Fatalf("files = %d, want 1", len(rep.Files))
	}
	if rep.Files[0].Tokens != 3 {
		t.Fatalf("tokens = %d, want 3", rep.Files[0].Tokens)
	}
}

func TestRunTextTable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), []byte("hello world\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if err := run([]string{dir}, &out, &errOut); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), "TOKENS") {
		t.Fatalf("table output = %q", out.String())
	}
}

func TestRunNoPaths(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run(nil, &out, &errOut); err == nil {
		t.Fatal("expected an error for missing paths")
	}
}
