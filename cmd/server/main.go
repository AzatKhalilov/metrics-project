package main

import (
	"flag"
	"log"
	"net/http"
	"strconv"

	config "github.com/AzatKhalilov/metrics-project/internal/config/server"
	"github.com/AzatKhalilov/metrics-project/internal/handler"
	"github.com/AzatKhalilov/metrics-project/internal/repository/memory"
	"github.com/AzatKhalilov/metrics-project/internal/service"
	"github.com/go-chi/chi/v5"
)

var appConfig *config.Config

func main() {
	appConfig = config.New()
	flag.Parse()

	log.Printf("Server listen on %s", appConfig.Addr.String())
	err := http.ListenAndServe(":"+strconv.Itoa(appConfig.Addr.Port), router())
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
	router.Get("/value/{type}/{name}", h.GetMetric)
	router.Get("/", h.Home)
	return router
}
