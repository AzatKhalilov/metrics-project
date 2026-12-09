package main

import (
	"log"
	"net/http"

	"github.com/AzatKhalilov/metrics-project/internal/handler"
	"github.com/AzatKhalilov/metrics-project/internal/repository/memory"
	"github.com/AzatKhalilov/metrics-project/internal/service"
	"github.com/go-chi/chi/v5"
)

func main() {
	parseFlags()
	log.Printf("Server listen on:%s", AppConfig.addr)
	err := http.ListenAndServe(AppConfig.addr, router())
	if err != nil {
		panic(err)
	}

}

func router() *chi.Mux {
	repository := memory.New()
	sv := service.New(repository)
	h := handler.New(sv)
	router := chi.NewRouter()
	router.Post("/update/{type}/{name}/{value}", h.UpdateMetric)
	router.Get("/value/{type}/{name}/{value}", h.GetMetric)
	router.Get("/", h.Home)
	return router
}
