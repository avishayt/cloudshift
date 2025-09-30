package service

import (
	"errors"
	"testing"
)

func TestHealthService_CheckHealth(t *testing.T) {

	// Mock store that simulates healthy state
	mockStore := &MockStore{
		healthCheckErr: nil,
	}

	healthService := NewHealthService(mockStore)
	response := healthService.CheckHealth()

	if response.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got %s", response.Status)
	}

	if response.Database != "healthy" {
		t.Errorf("Expected database status 'healthy', got %s", response.Database)
	}

	if response.Timestamp == "" {
		t.Error("Expected timestamp to be set")
	}
}

func TestHealthService_CheckHealth_DatabaseUnhealthy(t *testing.T) {

	// Mock store that simulates unhealthy state
	mockStore := &MockStore{
		healthCheckErr: errors.New("database connection failed"),
	}

	healthService := NewHealthService(mockStore)
	response := healthService.CheckHealth()

	if response.Status != "unhealthy" {
		t.Errorf("Expected status 'unhealthy', got %s", response.Status)
	}

	if response.Database != "unhealthy" {
		t.Errorf("Expected database status 'unhealthy', got %s", response.Database)
	}
}

// MockStore implements the HealthChecker interface for testing
type MockStore struct {
	healthCheckErr error
}

func (m *MockStore) HealthCheck() error {
	return m.healthCheckErr
}