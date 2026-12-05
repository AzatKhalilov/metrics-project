package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_router(t *testing.T) {
	type want struct {
		statusCode  int
		contentType string
	}
	server := httptest.NewServer(router())
	defer server.Close()
	tests := []struct {
		name      string
		url       string
		method    string
		pathValue map[string]any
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
			url:    "/value/gauge/test/25.6",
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
			resp, err := server.Client().Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()
			assert.Equal(t, tt.want.statusCode, resp.StatusCode)
			if tt.want.contentType != "" {
				contentType := strings.Split(resp.Header.Get("Content-Type"), ";")[0]
				assert.Equal(t, tt.want.contentType, contentType)
			}
		})
	}
}
