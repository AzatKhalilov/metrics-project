package memory

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
		{name: "Value exist", want: want{name: "test", value: float64(25.6), err: nil}},
		{name: "Value non-exist", want: want{name: "wrong", value: float64(25.6), err: ErrNotFound}},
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
				assert.ErrorIs(t, err, ErrNotFound)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want.value, v)
			}

		})
	}
}
func TestMemStorage_GetCounter(t *testing.T) {
	tests := []struct {
		name string

		want want
	}{
		{name: "Value exist", want: want{name: "test", value: int64(25), err: nil}},
		{name: "Value non-exist", want: want{name: "wrong", value: int64(25), err: ErrNotFound}},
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
				assert.ErrorIs(t, err, ErrNotFound)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want.value, v)
			}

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
