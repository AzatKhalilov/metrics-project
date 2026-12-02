package service

import (
	"github.com/AzatKhalilov/metrics-project/internal/repository"
)

type Service struct {
	Storage repository.Repository
}

func New(s repository.Repository) *Service {
	return &Service{
		Storage: s,
	}
}

func (srv *Service) UpdateGauge(name string, value float64) {
	srv.Storage.UpdateGauge(name, value)
}

func (srv *Service) UpdateCounter(name string, value int64) {
	v, err := srv.Storage.GetCounter(name)
	if err != nil {
		v = 0
	}
	srv.Storage.UpdateCounter(name, v+value)
}
