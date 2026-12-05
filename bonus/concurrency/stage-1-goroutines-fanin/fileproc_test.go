package fileproc

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func TestCountFile(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name    string
		content string
		lines   int
		words   int
	}{
		{"empty", "", 0, 0},
		{"one line", "раз два три", 1, 3},
		{"several lines", "a b\nc\n\nd e f\n", 4, 6},
		{"tabs and spaces", "  a\t b  \n\tc\t\n", 2, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := countFile(writeFile(t, dir, tt.name+".txt", tt.content))
			if got.Err != nil {
				t.Fatalf("unexpected error: %v", got.Err)
			}
			if got.Lines != tt.lines || got.Words != tt.words {
				t.Fatalf("got %d lines %d words, want %d and %d", got.Lines, got.Words, tt.lines, tt.words)
			}
		})
	}
}

func TestProcess(t *testing.T) {
	dir := t.TempDir()
	paths := []string{
		writeFile(t, dir, "a.txt", "one two\nthree\n"),
		writeFile(t, dir, "b.txt", "four\n"),
		filepath.Join(dir, "missing.txt"),
		writeFile(t, dir, "c.txt", "five six seven\n"),
	}

	for _, workers := range []int{0, 1, 3, 10} {
		stats := Process(paths, workers)
		if len(stats) != len(paths) {
			t.Fatalf("workers=%d: got %d stats, want %d", workers, len(stats), len(paths))
		}

		var lines, words, failed int
		for _, s := range stats {
			if s.Err != nil {
				failed++
				continue
			}
			lines += s.Lines
			words += s.Words
		}
		if lines != 4 || words != 7 || failed != 1 {
			t.Fatalf("workers=%d: got %d lines %d words %d failed", workers, lines, words, failed)
		}
	}
}

func TestProcessEmpty(t *testing.T) {
	if stats := Process(nil, 4); len(stats) != 0 {
		t.Fatalf("got %d stats, want 0", len(stats))
	}
}
