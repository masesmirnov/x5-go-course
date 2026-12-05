package fileproc

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func waitGoroutines(t *testing.T, want int) {
	t.Helper()
	for i := 0; i < 100 && runtime.NumGoroutine() > want; i++ {
		time.Sleep(time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > want {
		t.Fatalf("goroutine leak: was %d, now %d", want, got)
	}
}

func testPaths(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	return []string{
		writeFile(t, dir, "a.txt", "one two\nthree\n"),
		writeFile(t, dir, "b.txt", "four\n"),
		filepath.Join(dir, "missing.txt"),
		writeFile(t, dir, "c.txt", "five six seven\n"),
	}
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
			got := countFile(context.Background(), writeFile(t, dir, tt.name+".txt", tt.content))
			if got.Err != nil {
				t.Fatalf("unexpected error: %v", got.Err)
			}
			if got.Lines != tt.lines || got.Words != tt.words {
				t.Fatalf("got %d lines %d words, want %d and %d", got.Lines, got.Words, tt.lines, tt.words)
			}
		})
	}
}

func TestCountFileCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	path := writeFile(t, t.TempDir(), "big.txt", strings.Repeat("word\n", 1000))
	got := countFile(ctx, path)
	if !errors.Is(got.Err, context.Canceled) {
		t.Fatalf("got err %v, want context.Canceled", got.Err)
	}
	if got.Lines != 0 {
		t.Fatalf("got %d lines, want reading to stop at once", got.Lines)
	}
}

func TestProcess(t *testing.T) {
	paths := testPaths(t)
	before := runtime.NumGoroutine()

	for _, workers := range []int{0, 1, 3, 10} {
		stats, err := Process(context.Background(), paths, workers)
		if err != nil {
			t.Fatalf("workers=%d: unexpected error: %v", workers, err)
		}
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

	waitGoroutines(t, before)
}

func TestProcessStopped(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	expired, stop := context.WithTimeout(context.Background(), time.Nanosecond)
	defer stop()
	<-expired.Done()

	tests := []struct {
		name string
		ctx  context.Context
		want error
	}{
		{"canceled", canceled, context.Canceled},
		{"deadline", expired, context.DeadlineExceeded},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths := testPaths(t)
			before := runtime.NumGoroutine()

			_, err := Process(tt.ctx, paths, 2)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got err %v, want %v", err, tt.want)
			}

			waitGoroutines(t, before)
		})
	}
}
