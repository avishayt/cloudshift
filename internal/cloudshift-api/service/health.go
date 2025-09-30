package service

import (
	"time"
)

type HealthChecker interface {
	HealthCheck() error
}

type HealthService struct {
	store HealthChecker
}

func NewHealthService(store HealthChecker) *HealthService {
	return &HealthService{
		store: store,
	}
}

type HealthResponse struct {
	Status    string `json:"status"`
	Database  string `json:"database"`
	Timestamp string `json:"timestamp"`
}

func (s *HealthService) CheckHealth() *HealthResponse {
	response := &HealthResponse{
		Status:    "healthy",
		Database:  "healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	// Check database connectivity
	if err := s.store.HealthCheck(); err != nil {
		response.Status = "unhealthy"
		response.Database = "unhealthy"
	}

	return response
}