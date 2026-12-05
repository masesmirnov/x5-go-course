package main

import (
	"flag"
	"fmt"

	"fileproc"
)

func main() {
	workers := flag.Int("workers", 4, "число воркеров")
	flag.Parse()

	for _, s := range fileproc.Process(flag.Args(), *workers) {
		if s.Err != nil {
			fmt.Printf("%s: ошибка: %v\n", s.Path, s.Err)
			continue
		}
		fmt.Printf("%s: строк %d, слов %d\n", s.Path, s.Lines, s.Words)
	}
}
