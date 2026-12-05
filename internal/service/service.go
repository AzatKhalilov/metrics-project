package service

import (
	"errors"

	models "github.com/AzatKhalilov/metrics-project/internal/model"
	"github.com/AzatKhalilov/metrics-project/internal/repository"
)

type Service struct {
	Storage repository.Repositorier
}

var ErrNotFound = errors.New("Not found metric")
var ErrWrongMetricType = errors.New("Wrong metric type")

func New(s repository.Repositorier) *Service {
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

func (srv *Service) GetMetric(metricType string, name string) (*models.Metrics, error) {
	switch metricType {
	case models.Gauge:
		v, err := srv.Storage.GetGauge(name)
		if err != nil && errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return &models.Metrics{ID: name, MType: models.Gauge, Value: &v}, nil
	case models.Counter:
		v, err := srv.Storage.GetCounter(name)
		if err != nil && errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return &models.Metrics{ID: name, MType: models.Counter, Delta: &v}, nil
	default:
		return nil, ErrWrongMetricType
	}
}

func (srv *Service) GetAllGauge() ([]models.Metrics, error) {
	res, _ := srv.Storage.GetAllGauge()
	return res, nil
}

func (srv *Service) GetAllCounter() ([]models.Metrics, error) {
	res, _ := srv.Storage.GetAllCounter()
	return res, nil
}
