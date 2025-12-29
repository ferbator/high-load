package service

import (
	"context"

	"high-load/internal/domain"

	"github.com/go-redis/redis/v8"
)

type Service struct {
	Redis     *redis.Client
	Buffer    *domain.MetricsBuffer
	Ctx       context.Context
	Anomalies chan domain.AnalyticsResult
}

func New(redis *redis.Client) *Service {
	return &Service{
		Redis:     redis,
		Buffer:    domain.NewMetricsBuffer(50, 1000),
		Ctx:       context.Background(),
		Anomalies: make(chan domain.AnalyticsResult, 100),
	}
}
