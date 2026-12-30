package config_test

import (
	"testing"

	config "github.com/AzatKhalilov/metrics-project/internal/config/server"
	"github.com/AzatKhalilov/metrics-project/internal/net"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		envs    map[string]string
		want    config.Config
		wantErr bool
	}{
		{
			name: "по умолчанию",
			args: []string{},
			want: config.Config{
				Addr: net.NetAddress{
					Port: 8080,
				},
			},
		},
		{
			name: "приоритете из командной строки",
			args: []string{"-a", "https://127.0.0.1:9000"},
			want: config.Config{
				Addr: net.NetAddress{
					Host:   "127.0.0.1",
					Port:   9000,
					Scheme: "https",
				},
			},
		},
		{
			name: "приоритет из env переменных",
			args: []string{"-a", "https://127.0.0.1:9000"},
			envs: map[string]string{
				"ADDRESS": "0.0.0.0:8888",
			},
			want: config.Config{
				Addr: net.NetAddress{
					Host:   "0.0.0.0",
					Port:   8888,
					Scheme: "http",
				},
			},
		},
		{
			name:    "Неизвестный аргумент",
			args:    []string{"-unknown", "value"},
			wantErr: true,
		},
		{
			name: "Неправильный тип ADDRESS",
			args: []string{},
			envs: map[string]string{
				"ADDRESS": "не правильный формат",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ADDRESS", "")

			for k, v := range tt.envs {
				t.Setenv(k, v)
			}

			got, gotErr := config.New(tt.args)
			if tt.wantErr {
				require.Error(t, gotErr)
				return
			}
			require.NoError(t, gotErr)
			assert.Equal(t, tt.want, got)

		})
	}
}
