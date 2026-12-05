package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"workerpool"
)

func main() {
	addr := flag.String("addr", ":8080", "адрес сервера")
	workers := flag.Int("workers", 4, "число воркеров")
	queue := flag.Int("queue", 64, "размер очереди")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool := workerpool.New(*workers, *queue)
	srv := &http.Server{Handler: workerpool.NewMux(pool)}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("сервер запущен на %s (Ctrl+C для graceful shutdown)", ln.Addr())

	if err := workerpool.Run(ctx, srv, ln, 10*time.Second); err != nil {
		log.Printf("HTTP-сервер остановлен с ошибкой: %v", err)
	} else {
		log.Println("1/2 HTTP-сервер остановлен корректно")
	}

	drainCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := pool.Shutdown(drainCtx); err != nil {
		log.Printf("пул не успел доделать очередь: %v", err)
	} else {
		log.Println("2/2 пул воркеров остановлен, очередь доделана")
	}
}
