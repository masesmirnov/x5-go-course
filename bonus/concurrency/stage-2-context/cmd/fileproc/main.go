package main

import (
	"context"
	"flag"
	"fmt"
	"runtime"
	"time"

	"fileproc"
)

func main() {
	workers := flag.Int("workers", 4, "число воркеров")
	timeout := flag.Duration("timeout", 5*time.Second, "таймаут на весь прогон")
	flag.Parse()

	before := runtime.NumGoroutine()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	stats, err := fileproc.Process(ctx, flag.Args(), *workers)
	for _, s := range stats {
		if s.Err != nil {
			fmt.Printf("%s: ошибка: %v\n", s.Path, s.Err)
			continue
		}
		fmt.Printf("%s: строк %d, слов %d\n", s.Path, s.Lines, s.Words)
	}
	if err != nil {
		fmt.Println("прогон оборван:", err)
	}

	time.Sleep(10 * time.Millisecond)
	fmt.Printf("горутин: было %d, стало %d\n", before, runtime.NumGoroutine())
}
