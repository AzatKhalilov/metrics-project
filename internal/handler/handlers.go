package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	models "github.com/AzatKhalilov/metrics-project/internal/model"
	"github.com/AzatKhalilov/metrics-project/internal/service"
)

type Servicer interface {
	UpdateGauge(metricName string, value float64) error
	IncrementCounter(metricName string, value int64) error
	GetMetric(metricType string, name string) (*models.Metrics, error)
	GetAllGauge() ([]models.Metrics, error)
	GetAllCounter() ([]models.Metrics, error)
}

type Handlers struct {
	service Servicer
}

func New(s Servicer) *Handlers {
	return &Handlers{
		service: s,
	}
}

func (h *Handlers) UpdateMetric(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")
	if contentType != "" && !strings.HasPrefix(contentType, "text/plain") {
		http.Error(w, "Invalid Content-Type", http.StatusUnsupportedMediaType)
		return
	}
	metricType := r.PathValue("type")
	metricName := r.PathValue("name")
	metricValue := r.PathValue("value")
	if metricName == "" {
		http.NotFound(w, r)
		return
	}
	switch metricType {
	case models.Gauge:
		value, err := strconv.ParseFloat(metricValue, 64)
		if err != nil {
			http.Error(w, "Invalid gauge value", http.StatusBadRequest)
			return
		}
		err = h.service.UpdateGauge(metricName, value)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	case models.Counter:
		value, err := strconv.ParseInt(metricValue, 10, 64)
		if err != nil {
			http.Error(w, "Invalid counter value", http.StatusBadRequest)
			return
		}
		err = h.service.IncrementCounter(metricName, value)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	default:
		http.Error(w, "Unknow metric type", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (h *Handlers) UpdateMetricJSON(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")
	if contentType != "" && !strings.HasPrefix(contentType, "application/json") {
		http.Error(w, "Invalid Content-Type", http.StatusUnsupportedMediaType)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var value models.Metrics
	if err = json.Unmarshal(body, &value); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if value.ID == "" {
		http.NotFound(w, r)
		return
	}
	switch value.MType {
	case models.Gauge:
		err = h.service.UpdateGauge(value.ID, *value.Value)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	case models.Counter:
		err = h.service.IncrementCounter(value.ID, *value.Delta)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
	default:
		http.Error(w, "Unknow metric type", http.StatusBadRequest)
		return
	}
	metric, err := h.service.GetMetric(value.MType, value.ID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	resp, err := json.Marshal(metric)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(resp)
}

func (h *Handlers) GetMetric(w http.ResponseWriter, r *http.Request) {
	metricType := r.PathValue("type")
	metricName := r.PathValue("name")
	v, err := h.service.GetMetric(metricType, metricName)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	var res string
	switch metricType {
	case models.Gauge:
		res = strconv.FormatFloat(*v.Value, 'f', -1, 64)
	case models.Counter:
		res = strconv.FormatInt(*v.Delta, 10)
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(res))
}

func (h *Handlers) GetMetricJSON(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")
	if contentType != "" && !strings.HasPrefix(contentType, "application/json") {
		http.Error(w, "Invalid Content-Type", http.StatusUnsupportedMediaType)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var value models.Metrics
	if err = json.Unmarshal(body, &value); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if value.ID == "" {
		http.NotFound(w, r)
		return
	}
	v, err := h.service.GetMetric(value.MType, value.ID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	resp, err := json.Marshal(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(resp)
}

func (h *Handlers) Home(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html lang="en">
		<head>
			<meta charset="UTF-8">
			<meta name="viewport" content="width=device-width, initial-scale=1.0">
		</head>
		<body>
			<h1>Gauge</h1>
			<ul>
			%s
			</ul>
			<h1>Counter</h1>
			<ul>
			%s
			</ul>
		</body>
	</html>
	`
	gauges, err := h.service.GetAllGauge()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	var sb strings.Builder
	for _, v := range gauges {
		fmt.Fprintf(&sb, "<li>%s:%v</li>", v.ID, *v.Value)
	}
	gstr := sb.String()
	counters, err := h.service.GetAllCounter()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	sb.Reset()
	for _, v := range counters {
		fmt.Fprintf(&sb, "<li>%s:%v</li>", v.ID, *v.Delta)
	}

	res := fmt.Sprintf(html, gstr, sb.String())
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(res))
}
