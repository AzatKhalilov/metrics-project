package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"runtime"
	"time"

	config "github.com/AzatKhalilov/metrics-project/internal/config/agent"
	models "github.com/AzatKhalilov/metrics-project/internal/model"
)

type metrics struct {
	gauges  map[string]float64
	counter map[string]int64
}

var appConfig config.Config

func main() {
	var err error
	appConfig, err = config.New(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	m := &metrics{
		gauges: map[string]float64{},
		counter: map[string]int64{
			"PollCount": 0,
		},
	}
	lastSend := time.Now()
	pollInterval := time.Duration(appConfig.PollInterval) * time.Second
	reportInterval := time.Duration(appConfig.ReportInterval) * time.Second
	for {
		time.Sleep(pollInterval)
		poll(m)
		if time.Since(lastSend) >= reportInterval {
			send(m)
			lastSend = time.Now()
			m.counter["PollCount"] = 0
		}
	}
}

func poll(m *metrics) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	m.gauges["Alloc"] = float64(ms.Alloc)
	m.gauges["BuckHashSys"] = float64(ms.BuckHashSys)
	m.gauges["Frees"] = float64(ms.Frees)
	m.gauges["GCCPUFraction"] = float64(ms.GCCPUFraction)
	m.gauges["GCSys"] = float64(ms.GCSys)
	m.gauges["HeapAlloc"] = float64(ms.HeapAlloc)
	m.gauges["HeapIdle"] = float64(ms.HeapIdle)
	m.gauges["HeapInuse"] = float64(ms.HeapInuse)
	m.gauges["HeapObjects"] = float64(ms.HeapObjects)
	m.gauges["HeapReleased"] = float64(ms.HeapReleased)
	m.gauges["HeapSys"] = float64(ms.HeapSys)
	m.gauges["LastGC"] = float64(ms.LastGC)
	m.gauges["Lookups"] = float64(ms.Lookups)
	m.gauges["MCacheInuse"] = float64(ms.MCacheInuse)
	m.gauges["MCacheSys"] = float64(ms.MCacheSys)
	m.gauges["MSpanInuse"] = float64(ms.MSpanInuse)
	m.gauges["MSpanSys"] = float64(ms.MSpanSys)
	m.gauges["Mallocs"] = float64(ms.Mallocs)
	m.gauges["NextGC"] = float64(ms.NextGC)
	m.gauges["NumForcedGC"] = float64(ms.NumForcedGC)
	m.gauges["NumGC"] = float64(ms.NumGC)
	m.gauges["OtherSys"] = float64(ms.OtherSys)
	m.gauges["PauseTotalNs"] = float64(ms.PauseTotalNs)
	m.gauges["StackInuse"] = float64(ms.StackInuse)
	m.gauges["StackSys"] = float64(ms.StackSys)
	m.gauges["Sys"] = float64(ms.Sys)
	m.gauges["TotalAlloc"] = float64(ms.TotalAlloc)
	m.counter["PollCount"]++
	m.gauges["RandomValue"] = rand.Float64()
}

func send(m *metrics) {
	client := &http.Client{}
	metric := models.Metrics{
		MType: models.Gauge,
	}
	for k, v := range m.gauges {
		metric.ID = k
		metric.Value = &v
		raw, err := json.Marshal(metric)
		if err != nil {
			log.Println(err)
			return
		}
		body := io.NopCloser(bytes.NewReader(raw))
		b, err := client.Post(fmt.Sprintf("%s/update", appConfig.Addr.String()), "application/json", body)
		if err != nil {
			log.Println(err)
			continue
		}
		b.Body.Close()
	}
	metric.MType = models.Counter
	for k, v := range m.counter {
		metric.ID = k
		metric.Delta = &v
		raw, err := json.Marshal(metric)
		if err != nil {
			log.Println(err)
			return
		}
		body := io.NopCloser(bytes.NewReader(raw))
		b, err := client.Post(fmt.Sprintf("%s/update", appConfig.Addr.String()), "application/json", body)
		if err != nil {
			log.Println(err)
			continue
		}
		b.Body.Close()
	}
}
