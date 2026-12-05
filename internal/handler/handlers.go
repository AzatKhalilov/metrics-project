package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	models "github.com/AzatKhalilov/metrics-project/internal/model"
	"github.com/AzatKhalilov/metrics-project/internal/service"
)

type Handlers struct {
	service *service.Service
}

func New(s *service.Service) *Handlers {
	return &Handlers{
		service: s,
	}
}

func (h *Handlers) UpdateMetric(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not Allowed", http.StatusMethodNotAllowed)
		return
	}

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
		h.service.UpdateGauge(metricName, value)
	case models.Counter:
		value, err := strconv.ParseInt(metricValue, 10, 64)
		if err != nil {
			http.Error(w, "Invalid counter value", http.StatusBadRequest)
			return
		}
		h.service.UpdateCounter(metricName, value)
	default:
		http.Error(w, "Unknow metric type", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func (h *Handlers) GetMetric(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not Allowed", http.StatusMethodNotAllowed)
		return
	}
	metricType := r.PathValue("type")
	metricName := r.PathValue("name")
	v, err := h.service.GetMetric(metricType, metricName)
	if err != nil && errors.Is(err, service.ErrNotFound) {
		http.NotFound(w, r)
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

func (h *Handlers) Home(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html lang="en">
		<head>
			<meta charset="UTF-8">
			<meta name="viewport" content="width=device-width, initial-scale=1.0">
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
		</head>
	</html
	`
	gauges, err := h.service.GetAllGauge()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var sb strings.Builder
	for _, v := range gauges {
		fmt.Fprintf(&sb, "<li>%s:%v</li>", v.ID, *v.Value)
	}
	gstr := sb.String()
	counters, err := h.service.GetAllCounter()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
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
