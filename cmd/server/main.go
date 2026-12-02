package main

import (
	"log"
	"net/http"

	"github.com/AzatKhalilov/metrics-project/internal/handler"
	"github.com/AzatKhalilov/metrics-project/internal/repository/memory"
	"github.com/AzatKhalilov/metrics-project/internal/service"
)

func main() {
	repository := memory.New()
	sv := service.New(repository)
	h := handler.New(sv)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /update/{type}/{name}/{value}", h.MetricsHandler)
	log.Printf("Server listen on:%s", ":8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		panic(err)
	}

}
