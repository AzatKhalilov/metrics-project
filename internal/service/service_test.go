package service_test

import (
	"testing"

	"github.com/AzatKhalilov/metrics-project/internal/repository/memory"
	"github.com/AzatKhalilov/metrics-project/internal/service"
	"github.com/stretchr/testify/assert"
)

func TestService_UpdateGauge(t *testing.T) {
	s := service.New(memory.New())
	exp := 25.6
	s.UpdateGauge("test", exp)
	v, _ := s.Storage.GetGauge("test")
	assert.Equal(t, exp, v)
}

func TestService_UpdateCounter(t *testing.T) {
	s := service.New(memory.New())
	exp := int64(25)
	s.UpdateCounter("test", exp)
	v, _ := s.Storage.GetCounter("test")
	assert.Equal(t, exp, v)
}
