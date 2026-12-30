package handler

import (
	"net/http"
	"time"

	"go.uber.org/zap"
)

type responseData struct {
	size       int
	statusCode int
}

type loggingResponseWriter struct {
	http.ResponseWriter
	responseData *responseData
}

func (r *loggingResponseWriter) Write(b []byte) (int, error) {
	if r.responseData.statusCode == 0 {
		r.responseData.statusCode = http.StatusOK
	}
	size, err := r.ResponseWriter.Write(b)
	r.responseData.size += size
	return size, err
}

func (r *loggingResponseWriter) WriteHeader(statusCode int) {
	r.ResponseWriter.WriteHeader(statusCode)
	r.responseData.statusCode = statusCode
}

func WithLogging(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			respData := &responseData{
				statusCode: 0,
				size:       0,
			}

			lw := &loggingResponseWriter{
				ResponseWriter: w,
				responseData:   respData,
			}

			next.ServeHTTP(lw, r)

			if respData.statusCode == 0 {
				respData.statusCode = http.StatusOK
			}

			duration := time.Since(start)
			logger.Info("HTTP request",
				zap.String("uri", r.RequestURI),
				zap.String("method", r.Method),
				zap.Duration("duration", duration),
				zap.Int("status", respData.statusCode),
				zap.Int("size", respData.size),
			)
		})
	}
}
