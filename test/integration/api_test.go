//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/cloudshift/cloudshift/internal/cloudshift-api/service"
	"github.com/cloudshift/cloudshift/internal/store"
)

const (
	baseURL = "http://localhost:8080"
)

func TestHealthEndpoint(t *testing.T) {
	resp, err := http.Get(baseURL + "/healthz")
	if err != nil {
		t.Fatalf("Failed to make health check request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var health service.HealthResponse
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatalf("Failed to decode health response: %v", err)
	}

	if health.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got %s", health.Status)
	}
}

func TestOrganizationCRUD(t *testing.T) {
	// Test data
	orgName := fmt.Sprintf("test-org-%d", time.Now().Unix())
	createReq := service.CreateOrganizationRequest{
		Name:        orgName,
		DisplayName: "Test Organization",
		Description: "Test organization for integration testing",
	}

	// Create organization
	t.Run("CreateOrganization", func(t *testing.T) {
		body, _ := json.Marshal(createReq)
		resp, err := http.Post(baseURL+"/cloudapi/1.0.0/orgs", "application/json", bytes.NewBuffer(body))
		if err != nil {
			t.Fatalf("Failed to create organization: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusCreated {
			t.Errorf("Expected status 201, got %d", resp.StatusCode)
		}

		var org store.Organization
		if err := json.NewDecoder(resp.Body).Decode(&org); err != nil {
			t.Fatalf("Failed to decode organization response: %v", err)
		}

		if org.Name != orgName {
			t.Errorf("Expected name %s, got %s", orgName, org.Name)
		}

		if org.OrgUrn == "" {
			t.Error("Expected OrgUrn to be set")
		}
	})

	// List organizations
	t.Run("ListOrganizations", func(t *testing.T) {
		resp, err := http.Get(baseURL + "/cloudapi/1.0.0/orgs")
		if err != nil {
			t.Fatalf("Failed to list organizations: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var listResp service.ListOrganizationsResponse
		if err := json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
			t.Fatalf("Failed to decode list response: %v", err)
		}

		if len(listResp.Organizations) == 0 {
			t.Error("Expected at least one organization")
		}

		// Find our test organization
		found := false
		for _, org := range listResp.Organizations {
			if org.Name == orgName {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("Test organization %s not found in list", orgName)
		}
	})

	// Get organization by name
	t.Run("GetOrganization", func(t *testing.T) {
		resp, err := http.Get(baseURL + "/cloudapi/1.0.0/orgs/" + orgName)
		if err != nil {
			t.Fatalf("Failed to get organization: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var org store.Organization
		if err := json.NewDecoder(resp.Body).Decode(&org); err != nil {
			t.Fatalf("Failed to decode organization response: %v", err)
		}

		if org.Name != orgName {
			t.Errorf("Expected name %s, got %s", orgName, org.Name)
		}
	})

	// Update organization
	t.Run("UpdateOrganization", func(t *testing.T) {
		newDisplayName := "Updated Test Organization"
		updateReq := service.UpdateOrganizationRequest{
			DisplayName: &newDisplayName,
		}

		body, _ := json.Marshal(updateReq)
		req, _ := http.NewRequest("PUT", baseURL+"/cloudapi/1.0.0/orgs/"+orgName, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("Failed to update organization: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got %d", resp.StatusCode)
		}

		var org store.Organization
		if err := json.NewDecoder(resp.Body).Decode(&org); err != nil {
			t.Fatalf("Failed to decode organization response: %v", err)
		}

		if org.DisplayName != newDisplayName {
			t.Errorf("Expected display name %s, got %s", newDisplayName, org.DisplayName)
		}
	})

	// Delete organization
	t.Run("DeleteOrganization", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", baseURL+"/cloudapi/1.0.0/orgs/"+orgName, nil)

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("Failed to delete organization: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusNoContent {
			t.Errorf("Expected status 204, got %d", resp.StatusCode)
		}

		// Verify organization is deleted
		getResp, err := http.Get(baseURL + "/cloudapi/1.0.0/orgs/" + orgName)
		if err != nil {
			t.Fatalf("Failed to verify deletion: %v", err)
		}
		defer getResp.Body.Close()

		if getResp.StatusCode != http.StatusNotFound {
			t.Errorf("Expected status 404 after deletion, got %d", getResp.StatusCode)
		}
	})
}