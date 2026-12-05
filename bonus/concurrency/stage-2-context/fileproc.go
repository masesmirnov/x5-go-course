package fileproc

import (
	"bufio"
	"context"
	"os"
	"sort"
	"strings"
	"sync"
)

type Stat struct {
	Path  string
	Lines int
	Words int
	Err   error
}

func countFile(ctx context.Context, path string) Stat {
	f, err := os.Open(path)
	if err != nil {
		return Stat{Path: path, Err: err}
	}
	defer func() { _ = f.Close() }()

	s := Stat{Path: path}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		select {
		case <-ctx.Done():
			s.Err = ctx.Err()
			return s
		default:
		}
		s.Lines++
		s.Words += len(strings.Fields(sc.Text()))
	}
	s.Err = sc.Err()
	return s
}

func worker(ctx context.Context, jobs <-chan string, results chan<- Stat, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case path, ok := <-jobs:
			if !ok {
				return
			}
			select {
			case results <- countFile(ctx, path):
			case <-ctx.Done():
				return
			}
		}
	}
}

func Process(ctx context.Context, paths []string, workers int) ([]Stat, error) {
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan string)
	results := make(chan Stat, len(paths))
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker(ctx, jobs, results, &wg)
	}

	go func() {
		defer close(jobs)
		for _, p := range paths {
			select {
			case jobs <- p:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	stats := make([]Stat, 0, len(paths))
	for s := range results {
		stats = append(stats, s)
	}
	sort.Slice(stats, func(i, j int) bool { return stats[i].Path < stats[j].Path })
	return stats, ctx.Err()
}
