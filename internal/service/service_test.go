package service_test

import (
	"testing"

	models "github.com/AzatKhalilov/metrics-project/internal/model"
	"github.com/AzatKhalilov/metrics-project/internal/repository/memory"
	"github.com/AzatKhalilov/metrics-project/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_UpdateGauge(t *testing.T) {
	s := service.New(memory.New())
	exp := 25.6
	s.UpdateGauge("test", exp)
	v, err := s.GetMetric(models.Gauge, "test")
	require.NoError(t, err)
	assert.Equal(t, exp, *v.Value)
}

func TestService_IncrementCounter(t *testing.T) {
	s := service.New(memory.New())
	exp := int64(25)
	s.IncrementCounter("test", exp)
	v, err := s.GetMetric(models.Counter, "test")
	require.NoError(t, err)
	assert.Equal(t, exp, *v.Delta)
	exp = 30
	s.IncrementCounter("test", 5)
	v, err = s.GetMetric(models.Counter, "test")
	require.NoError(t, err)
	assert.Equal(t, exp, *v.Delta)
}

func TestService_GetMetric(t *testing.T) {
	type want struct {
		metric models.Metrics
		err    error
	}
	m := memory.New()
	m.UpdateGauge("HeapAlloc", 25.6)
	m.UpdateCounter("Counter", 25)
	s := service.New(m)
	tests := []struct {
		name string
		want want
	}{
		{
			name: "Успешное получение Gauge",
			want: want{metric: models.Metrics{ID: "HeapAlloc", MType: models.Gauge, Value: new(25.6)}}},
		{
			name: "Успешное получение Counter",
			want: want{metric: models.Metrics{ID: "Counter", MType: models.Counter, Delta: new(int64(25))}},
		},
		{
			name: "Нет Gauge",
			want: want{metric: models.Metrics{ID: "NoGauge", MType: models.Gauge, Value: new(25.6)}, err: service.ErrNotFound},
		},
		{
			name: "Нет Counter",
			want: want{metric: models.Metrics{ID: "NoCounter", MType: models.Counter, Delta: new(int64(25))}, err: service.ErrNotFound},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := s.GetMetric(tt.want.metric.MType, tt.want.metric.ID)
			if tt.want.err != nil {
				require.ErrorIs(t, err, tt.want.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, &tt.want.metric, m)
		})
	}
}
