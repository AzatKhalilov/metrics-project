package memory

import (
	"testing"

	models "github.com/AzatKhalilov/metrics-project/internal/model"
	"github.com/AzatKhalilov/metrics-project/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type want struct {
	value any
	err   error
	name  string
}

func TestMemStorage_GetGauge(t *testing.T) {
	tests := []struct {
		name string

		want want
	}{
		{name: "Проверка что значение существует", want: want{name: "test", value: float64(25.6), err: nil}},
		{name: "Проверка что значение отсутствует", want: want{name: "wrong", value: float64(25.6), err: repository.ErrNotFound}},
	}
	s := MemStorage{
		gauge: map[string]float64{
			"test": 25.6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			v, err := s.GetGauge(tt.want.name)
			if err != nil {
				assert.ErrorIs(t, err, repository.ErrNotFound)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want.value, v)

		})
	}
}
func TestMemStorage_GetCounter(t *testing.T) {
	tests := []struct {
		name string

		want want
	}{
		{name: "Проверка что значение существует", want: want{name: "test", value: int64(25), err: nil}},
		{name: "Проверка что значение отсутствует", want: want{name: "wrong", value: int64(25), err: repository.ErrNotFound}},
	}
	s := MemStorage{
		counter: map[string]int64{
			"test": 25,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			v, err := s.GetCounter(tt.want.name)
			if err != nil {
				assert.ErrorIs(t, err, repository.ErrNotFound)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want.value, v)

		})
	}
}

func TestMemStorage_UpdateGauge(t *testing.T) {
	s := MemStorage{
		gauge: map[string]float64{},
	}
	const expValue = 25.6
	s.UpdateGauge("test", expValue)
	v, _ := s.GetGauge("test")
	assert.Equal(t, expValue, v)
}

func TestMemStorage_UpdateCounter(t *testing.T) {
	s := MemStorage{
		counter: map[string]int64{},
	}
	const expValue = int64(25)
	s.UpdateCounter("test", expValue)
	v, _ := s.GetCounter("test")
	assert.Equal(t, expValue, v)
}

func TestMemStorage_GetAllGauge(t *testing.T) {
	tests := []struct {
		name string
		want models.Metrics
	}{
		{
			name: "Проверка что получаем все значения",
			want: models.Metrics{ID: "Heap", MType: models.Gauge, Value: new(25.6)},
		},
	}
	s := MemStorage{
		gauge: map[string]float64{
			"Heap": 25.6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := s.GetAllGauge()
			require.NoError(t, err)
			assert.Len(t, res, 1)
			assert.Contains(t, res, tt.want)
		})
	}
}

func TestMemStorage_GetAllCounters(t *testing.T) {
	tests := []struct {
		name string
		want models.Metrics
	}{
		{
			name: "Проверка что получаем все значения",
			want: models.Metrics{ID: "Heap", MType: models.Counter, Delta: new(int64(25))},
		},
	}
	s := MemStorage{
		counter: map[string]int64{
			"Heap": 25,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := s.GetAllCounter()
			require.NoError(t, err)
			assert.Len(t, res, 1)
			assert.Contains(t, res, tt.want)
		})
	}
}
