package memory

import (
	"sync"

	models "github.com/AzatKhalilov/metrics-project/internal/model"
	"github.com/AzatKhalilov/metrics-project/internal/repository"
)

type MemStorage struct {
	counter map[string]int64
	gauge   map[string]float64
	mu      sync.RWMutex
}

func New() *MemStorage {
	return &MemStorage{
		counter: map[string]int64{},
		gauge:   map[string]float64{},
	}
}

func (s *MemStorage) GetGauge(name string) (float64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.gauge[name]
	if !ok {
		return 0, repository.ErrNotFound
	}
	return v, nil
}
func (s *MemStorage) UpdateGauge(name string, value float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gauge[name] = value
	return nil
}

func (s *MemStorage) GetCounter(name string) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.counter[name]
	if !ok {
		return 0, repository.ErrNotFound
	}
	return v, nil
}

func (s *MemStorage) UpdateCounter(name string, value int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counter[name] = value
	return nil
}

func (s *MemStorage) GetAllGauge() ([]models.Metrics, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := make([]models.Metrics, 0, len(s.gauge))
	for k, v := range s.gauge {
		res = append(res, models.Metrics{
			ID:    k,
			MType: models.Gauge,
			Value: new(v),
		})
	}
	return res, nil
}

func (s *MemStorage) GetAllCounter() ([]models.Metrics, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := make([]models.Metrics, 0, len(s.counter))
	for k, v := range s.counter {
		res = append(res, models.Metrics{
			ID:    k,
			MType: models.Counter,
			Delta: new(v),
		})
	}
	return res, nil
}
