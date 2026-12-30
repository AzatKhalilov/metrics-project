package config_test

import (
	"testing"

	config "github.com/AzatKhalilov/metrics-project/internal/config/agent"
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
					Host:   "localhost",
					Port:   8080,
					Scheme: "http",
				},
				ReportInterval: 10,
				PollInterval:   2,
			},
		},
		{
			name: "приоритете из командной строки",
			args: []string{"-a", "https://127.0.0.1:9000", "-r", "5", "-p", "1"},
			want: config.Config{
				Addr: net.NetAddress{
					Host:   "127.0.0.1",
					Port:   9000,
					Scheme: "https",
				},
				ReportInterval: 5,
				PollInterval:   1,
			},
		},
		{
			name: "приоритет из env переменных",
			args: []string{"-a", "https://127.0.0.1:9000", "-r", "5", "-p", "1"},
			envs: map[string]string{
				"ADDRESS":         "0.0.0.0:8888",
				"REPORT_INTERVAL": "25",
				"POLL_INTERVAL":   "3",
			},
			want: config.Config{
				Addr: net.NetAddress{
					Host:   "0.0.0.0",
					Port:   8888,
					Scheme: "http",
				},
				ReportInterval: 25,
				PollInterval:   3,
			},
		},
		{
			name: "частично из переменных или аргументов или по умолчанию",
			args: []string{"-r", "5"},
			envs: map[string]string{
				"ADDRESS": "0.0.0.0:8888",
			},
			want: config.Config{
				Addr: net.NetAddress{
					Host:   "0.0.0.0",
					Port:   8888,
					Scheme: "http",
				},
				ReportInterval: 5,
				PollInterval:   2,
			},
		},
		{
			name:    "Неизвестный аргумент",
			args:    []string{"-unknown", "value"},
			wantErr: true,
		},
		{
			name: "Неправильный тип REPORT_INTERVAL",
			args: []string{},
			envs: map[string]string{
				"REPORT_INTERVAL": "не число",
			},
			wantErr: true,
		},
		{
			name: "Неправильный тип POLL_INTERVAL",
			args: []string{},
			envs: map[string]string{
				"POLL_INTERVAL": "не число",
			},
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
			t.Setenv("REPORT_INTERVAL", "")
			t.Setenv("POLL_INTERVAL", "")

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
