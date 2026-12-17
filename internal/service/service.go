package service

import (
	"errors"

	models "github.com/AzatKhalilov/metrics-project/internal/model"
	"github.com/AzatKhalilov/metrics-project/internal/repository"
)

type Repositorier interface {
	GetGauge(name string) (float64, error)
	GetCounter(name string) (int64, error)
	UpdateGauge(name string, value float64) error
	UpdateCounter(name string, value int64) error
	GetAllGauge() ([]models.Metrics, error)
	GetAllCounter() ([]models.Metrics, error)
}

type Service struct {
	storage Repositorier
}

var ErrNotFound = errors.New("not found metric")
var ErrWrongMetricType = errors.New("wrong metric type")

func New(s Repositorier) *Service {
	return &Service{
		storage: s,
	}
}

func (srv *Service) UpdateGauge(name string, value float64) error {
	return srv.storage.UpdateGauge(name, value)
}

func (srv *Service) IncrementCounter(name string, value int64) error {
	v, err := srv.storage.GetCounter(name)
	if err != nil {
		v = 0
	}
	return srv.storage.UpdateCounter(name, v+value)
}

func (srv *Service) GetMetric(metricType string, name string) (*models.Metrics, error) {
	switch metricType {
	case models.Gauge:
		v, err := srv.storage.GetGauge(name)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		return &models.Metrics{ID: name, MType: models.Gauge, Value: &v}, nil
	case models.Counter:
		v, err := srv.storage.GetCounter(name)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		return &models.Metrics{ID: name, MType: models.Counter, Delta: &v}, nil
	default:
		return nil, ErrWrongMetricType
	}
}

func (srv *Service) GetAllGauge() ([]models.Metrics, error) {
	res, err := srv.storage.GetAllGauge()
	return res, err
}

func (srv *Service) GetAllCounter() ([]models.Metrics, error) {
	res, err := srv.storage.GetAllCounter()
	return res, err
}
