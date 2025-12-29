package main

import (
	"high-load/internal/config"
	"high-load/internal/service"
	transport "high-load/internal/transport/http"
	"log"
	"net/http"

	"github.com/go-redis/redis/v8"
)

func main() {
	cfg := config.Load()

	client := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	svc := service.New(client)
	handler := &transport.Handler{Svc: svc}
	router := transport.NewRouter(handler)

	log.Printf("Server started on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, router))
}
