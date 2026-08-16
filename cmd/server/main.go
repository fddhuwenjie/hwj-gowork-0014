package main

import (
	"log"
	"net/http"

	"firehose/internal/api"
	"firehose/internal/clock"
	"firehose/internal/service"
	"firehose/internal/store"
)

func main() {
	memStore := store.NewMemoryStore()
	realClock := clock.NewRealClock()
	hoseService := service.NewHoseService(memStore, realClock)
	handler := api.NewHandler(hoseService)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	log.Println("消防水带压力试验服务启动，监听 :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
