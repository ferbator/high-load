package service

import (
	"encoding/json"
	"fmt"

	"math"
	"time"

	"high-load/internal/domain"
	"high-load/internal/mathutil"
	"high-load/internal/observability"
)

func (s *Service) ProcessMetric(metric domain.Metric) {
	s.Buffer.Add(metric.DeviceID, metric.CPU)

	observability.MetricsProcessed.Inc()
	observability.CurrentRPS.Set(metric.RPS)

	go s.cache(metric)
	go s.analyze(metric)
}

func (s *Service) analyze(metric domain.Metric) {
	values := s.Buffer.Window(metric.DeviceID)
	avg := mathutil.Average(values)
	std := mathutil.StdDev(values, avg)

	var z float64
	if std > 0 {
		z = (metric.CPU - avg) / std
	}

	isAnomaly := math.Abs(z) > 2
	if isAnomaly {
		observability.AnomaliesDetected.Inc()
	}

	select {
	case s.Anomalies <- domain.AnalyticsResult{
		DeviceID:       metric.DeviceID,
		RollingAverage: avg,
		ZScore:         z,
		IsAnomaly:      isAnomaly,
		Timestamp:      metric.Timestamp,
		Value:          metric.CPU,
	}:
	default:
	}
}

func (s *Service) cache(metric domain.Metric) {
	data, _ := json.Marshal(metric)
	key := fmt.Sprintf("metric:%s:%d", metric.DeviceID, metric.Timestamp)
	s.Redis.Set(s.Ctx, key, data, 10*time.Minute)
}
