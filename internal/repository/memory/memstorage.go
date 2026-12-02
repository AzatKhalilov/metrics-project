package memory

import (
	"errors"

	"github.com/AzatKhalilov/metrics-project/internal/repository"
)

type MemStorage struct {
	counter map[string]int64
	gauge   map[string]float64
}

var ErrNotFound = errors.New("not found")

func New() repository.Repository {
	return &MemStorage{
		counter: map[string]int64{},
		gauge:   map[string]float64{},
	}
}

func (s *MemStorage) GetGauge(name string) (float64, error) {
	v, ok := s.gauge[name]
	if !ok {
		return 0, ErrNotFound
	}
	return v, nil
}
func (s *MemStorage) UpdateGauge(name string, value float64) error {
	s.gauge[name] = value
	return nil
}

func (s *MemStorage) GetCounter(name string) (int64, error) {
	v, ok := s.counter[name]
	if !ok {
		return 0, ErrNotFound
	}
	return v, nil
}

func (s *MemStorage) UpdateCounter(name string, value int64) error {
	s.counter[name] = value
	return nil
}


