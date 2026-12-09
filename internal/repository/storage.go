package repository

import (
	"errors"

	models "github.com/AzatKhalilov/metrics-project/internal/model"
)

var ErrNotFound = errors.New("Not found")

type Repositorier interface {
	GetGauge(name string) (float64, error)
	GetCounter(name string) (int64, error)
	UpdateGauge(name string, value float64) error
	UpdateCounter(name string, value int64) error
	GetAllGauge() ([]models.Metrics, error)
	GetAllCounter() ([]models.Metrics, error)
}
