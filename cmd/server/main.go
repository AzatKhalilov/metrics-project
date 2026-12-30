package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	config "github.com/AzatKhalilov/metrics-project/internal/config/server"
	"github.com/AzatKhalilov/metrics-project/internal/handler"
	"github.com/AzatKhalilov/metrics-project/internal/repository/memory"
	"github.com/AzatKhalilov/metrics-project/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

var appConfig config.Config

func main() {
	var err error
	appConfig, err = config.New(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Server listen on %s", appConfig.Addr.String())
	err = http.ListenAndServe(":"+strconv.Itoa(appConfig.Addr.Port), router())
	if err != nil {
		log.Fatal(err)
	}

}

func router() *chi.Mux {
	repository := memory.New()
	sv := service.New(repository)
	h := handler.New(sv)
	logger, _ := zap.NewProduction()
	router := chi.NewRouter()
	router.Use(handler.WithLogging(logger))
	router.Post("/update/{type}/{name}/{value}", h.UpdateMetric)
	router.Get("/value/{type}/{name}", h.GetMetric)
	router.Get("/", h.Home)
	return router
}
