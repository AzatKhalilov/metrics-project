package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	models "github.com/AzatKhalilov/metrics-project/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_router(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
		metric      *models.Metrics
	}
	server := httptest.NewServer(router())
	defer server.Close()
	tests := []struct {
		name      string
		url       string
		method    string
		pathValue map[string]any
		metric    *models.Metrics
		want      want
	}{
		{
			name:   "Запись метрики",
			url:    "/update/gauge/test/25.6",
			method: http.MethodPost,
			pathValue: map[string]any{
				"test": 25.6,
			},
			want: want{statusCode: http.StatusOK},
		},
		{
			name:   "Получение метрики",
			url:    "/value/gauge/test",
			method: http.MethodGet,
			pathValue: map[string]any{
				"test": 25.6,
			},
			want: want{statusCode: http.StatusOK},
		},
		{
			name:   "Метрика не существует",
			url:    "/value/gauge/wrong/25.6",
			method: http.MethodGet,
			pathValue: map[string]any{
				"test": 25.6,
			},
			want: want{statusCode: http.StatusNotFound},
		},
		{
			name:   "Получение всех метрик",
			url:    "/",
			method: http.MethodGet,
			want:   want{statusCode: http.StatusOK, contentType: "text/html"},
		},
		{
			name:   "Установка gauge через POST",
			url:    "/update",
			method: http.MethodPost,
			metric: &models.Metrics{
				ID:    "test",
				MType: models.Gauge,
				Value: new(25.0),
			},
			want: want{statusCode: http.StatusOK},
		},
		{
			name:   "Получение gauge через POST",
			url:    "/value",
			method: http.MethodPost,
			metric: &models.Metrics{
				ID:    "test",
				MType: models.Gauge,
			},
			want: want{statusCode: http.StatusOK, metric: &models.Metrics{
				ID:    "test",
				MType: models.Gauge,
				Value: new(25.0),
			}},
		},
		{
			name:   "Получение counter через POST",
			url:    "/value",
			method: http.MethodPost,
			metric: &models.Metrics{
				ID:    "test",
				MType: models.Counter,
			},
			want: want{statusCode: http.StatusNotFound, metric: &models.Metrics{
				ID:    "test",
				MType: models.Counter,
				Delta: new(int64(0)),
			}},
		},
		{
			name:   "Установка counter через POST",
			url:    "/update/",
			method: http.MethodPost,
			metric: &models.Metrics{
				ID:    "test",
				MType: models.Counter,
				Delta: new(int64(24)),
			},
			want: want{statusCode: http.StatusOK},
		},
		{
			name:   "Получение counter через POST",
			url:    "/value",
			method: http.MethodPost,
			metric: &models.Metrics{
				ID:    "test",
				MType: models.Counter,
			},
			want: want{statusCode: http.StatusOK, metric: &models.Metrics{
				ID:    "test",
				MType: models.Counter,
				Delta: new(int64(24)),
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, server.URL+tt.url, nil)
			require.NoError(t, err)
			if tt.pathValue != nil {
				for k, v := range tt.pathValue {
					var valStr string
					switch v := v.(type) {
					case float64:
						valStr = strconv.FormatFloat(v, 'f', -1, 64)
					case int64:
						valStr = strconv.FormatInt(v, 10)
					default:
						valStr = fmt.Sprintf("%v", v)
					}
					req.SetPathValue(k, valStr)
				}

			}
			if tt.metric != nil {
				raw, err := json.Marshal(tt.metric)
				require.NoError(t, err)
				req.Body = io.NopCloser(bytes.NewReader(raw))
				req.ContentLength = int64(len(raw))
				req.Header.Set("Content-Type", "application/json")
			}
			resp, err := server.Client().Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()
			assert.Equal(t, tt.want.statusCode, resp.StatusCode)
			if tt.want.contentType != "" {
				contentType := strings.Split(resp.Header.Get("Content-Type"), ";")[0]
				assert.Equal(t, tt.want.contentType, contentType)
			}
			if tt.want.metric != nil && resp.StatusCode != http.StatusNotFound {
				var body models.Metrics
				raw, err := io.ReadAll(resp.Body)
				require.NoError(t, err)
				err = json.Unmarshal(raw, &body)
				require.NoError(t, err)
				assert.Equal(t, tt.want.metric, &body)
			}
		})
	}
}
