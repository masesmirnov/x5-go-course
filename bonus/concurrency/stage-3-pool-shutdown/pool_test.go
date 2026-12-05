package workerpool

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"
)

func waitGoroutines(t *testing.T, want int) {
	t.Helper()
	for i := 0; i < 100 && runtime.NumGoroutine() > want; i++ {
		time.Sleep(time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > want {
		t.Fatalf("goroutine leak: was %d, now %d", want, got)
	}
}

func TestPoolRunsAll(t *testing.T) {
	before := runtime.NumGoroutine()
	p := New(3, 10)

	var mu sync.Mutex
	done := 0
	for i := 0; i < 50; i++ {
		err := p.Submit(context.Background(), func() {
			mu.Lock()
			defer mu.Unlock()
			done++
		})
		if err != nil {
			t.Fatalf("submit: %v", err)
		}
	}

	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	if done != 50 {
		t.Fatalf("got %d done tasks, want 50", done)
	}

	waitGoroutines(t, before)
}

func TestPoolBoundedConcurrency(t *testing.T) {
	p := New(2, 10)

	var mu sync.Mutex
	running, peak := 0, 0
	for i := 0; i < 10; i++ {
		_ = p.Submit(context.Background(), func() {
			mu.Lock()
			running++
			if running > peak {
				peak = running
			}
			mu.Unlock()

			time.Sleep(5 * time.Millisecond)

			mu.Lock()
			running--
			mu.Unlock()
		})
	}

	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	if peak > 2 {
		t.Fatalf("got %d tasks at once, want at most 2", peak)
	}
}

func TestSubmitAfterShutdown(t *testing.T) {
	p := New(1, 1)
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("second shutdown: %v", err)
	}

	if err := p.Submit(context.Background(), func() {}); !errors.Is(err, ErrPoolClosed) {
		t.Fatalf("got err %v, want ErrPoolClosed", err)
	}
}

func TestSubmitFullQueue(t *testing.T) {
	p := New(1, 0)
	release := make(chan struct{})
	if err := p.Submit(context.Background(), func() { <-release }); err != nil {
		t.Fatalf("submit: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := p.Submit(ctx, func() {}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got err %v, want context.DeadlineExceeded", err)
	}

	close(release)
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

func TestShutdownTimeout(t *testing.T) {
	p := New(1, 1)
	release := make(chan struct{})
	_ = p.Submit(context.Background(), func() { <-release })

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := p.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got err %v, want context.DeadlineExceeded", err)
	}

	close(release)
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown after release: %v", err)
	}
}
