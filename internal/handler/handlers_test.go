package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	models "github.com/AzatKhalilov/metrics-project/internal/model"
	"github.com/AzatKhalilov/metrics-project/internal/repository/memory"
	"github.com/AzatKhalilov/metrics-project/internal/service"
	"github.com/stretchr/testify/assert"
)

type want struct {
	statusCode int
}
type testCase struct {
	name        string
	method      string
	contentType string
	metricType  string
	metricName  string
	metricValue any
	want        want
}

func TestMetricHandler(t *testing.T) {
	tests := []testCase{
		{
			name:        "Проверка типа метода",
			method:      http.MethodGet,
			contentType: "text/plain",

			want: want{
				statusCode: http.StatusMethodNotAllowed,
			},
		},
		{
			name:        "Проверка Content-type",
			method:      http.MethodPost,
			contentType: "application/json",
			want: want{
				statusCode: http.StatusUnsupportedMediaType,
			},
		},
		{
			name:        "Проверка пустого name",
			method:      http.MethodPost,
			contentType: "text/plain",
			metricType:  models.Gauge,
			metricName:  "",
			metricValue: float64(23.5),
			want: want{
				statusCode: http.StatusNotFound,
			},
		},
		{
			name:        "Проверка значения gauge",
			method:      http.MethodPost,
			contentType: "text/plain",
			metricType:  models.Gauge,
			metricName:  "test",
			metricValue: "noGaugeValue",
			want: want{
				statusCode: http.StatusBadRequest,
			},
		},
		{
			name:        "Проверка  значения counter",
			method:      http.MethodPost,
			contentType: "text/plain",
			metricType:  models.Counter,
			metricName:  "test",
			metricValue: "noCounterValue",
			want: want{
				statusCode: http.StatusBadRequest,
			},
		},
		{
			name:        "Проверка успешного прохождения",
			method:      http.MethodPost,
			contentType: "text/plain",
			metricType:  models.Counter,
			metricName:  "test",
			metricValue: 12,
			want: want{
				statusCode: http.StatusOK,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rep := memory.New()
			h := New(service.New(rep))
			target := fmt.Sprintf("/update/%s/%s/%v", tc.metricType, tc.metricName, tc.metricValue)
			r := httptest.NewRequest(tc.method, target, nil)
			r.Header.Set("Content-Type", tc.contentType)
			r.SetPathValue("type", tc.metricType)
			r.SetPathValue("name", tc.metricName)
			var valStr string
			switch v := tc.metricValue.(type) {
			case float64:
				valStr = strconv.FormatFloat(v, 'f', -1, 64)
			case int64:
				valStr = strconv.FormatInt(v, 10)
			default:
				valStr = fmt.Sprintf("%v", v)
			}
			r.SetPathValue("value", valStr)
			w := httptest.NewRecorder()
			h.UpdateMetric(w, r)
			res := w.Result()
			assert.Equal(t, tc.want.statusCode, res.StatusCode)
		})
	}
}
