package service

import (
	"fmt"
	"strings"

	"github.com/cloudshift/cloudshift/internal/store"
	"go.uber.org/zap"
)

type OrganizationService struct {
	store  *store.OrganizationStore
	logger *zap.Logger
}

func NewOrganizationService(store *store.OrganizationStore, logger *zap.Logger) *OrganizationService {
	return &OrganizationService{
		store:  store,
		logger: logger,
	}
}

type CreateOrganizationRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=128"`
	DisplayName string `json:"displayName" validate:"required,min=1,max=128"`
	Description string `json:"description" validate:"max=256"`
	IsEnabled   *bool  `json:"isEnabled,omitempty"`
}

type UpdateOrganizationRequest struct {
	DisplayName   *string `json:"displayName,omitempty" validate:"omitempty,min=1,max=128"`
	Description   *string `json:"description,omitempty" validate:"omitempty,max=256"`
	IsEnabled     *bool   `json:"isEnabled,omitempty"`
	CanManageOrgs *bool   `json:"canManageOrgs,omitempty"`
	CanPublish    *bool   `json:"canPublish,omitempty"`
}

type UpdateOIDCRequest struct {
	Enabled      *bool   `json:"enabled,omitempty"`
	Issuer       *string `json:"issuer,omitempty" validate:"omitempty,url"`
	ClientID     *string `json:"clientId,omitempty" validate:"omitempty,min=1"`
	ClientSecret *string `json:"clientSecret,omitempty" validate:"omitempty,min=1"`
	JWKSUri      *string `json:"jwksUri,omitempty" validate:"omitempty,url"`
	Scopes       *string `json:"scopes,omitempty"`
}

type ListOrganizationsResponse struct {
	Organizations []*store.Organization `json:"organizations"`
	Total         int64                 `json:"total"`
	Page          int                   `json:"page"`
	PageSize      int                   `json:"pageSize"`
}

func (s *OrganizationService) CreateOrganization(req *CreateOrganizationRequest) (*store.Organization, error) {
	// Validate organization name is unique
	exists, err := s.store.Exists(req.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to check organization existence: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("organization with name '%s' already exists", req.Name)
	}

	// Create organization
	org := &store.Organization{
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Description: req.Description,
		IsEnabled:   true,
	}

	if req.IsEnabled != nil {
		org.IsEnabled = *req.IsEnabled
	}

	if err := s.store.Create(org); err != nil {
		return nil, fmt.Errorf("failed to create organization: %w", err)
	}

	s.logger.Info("Organization created",
		zap.String("orgUrn", org.OrgUrn),
		zap.String("name", org.Name),
	)

	return org, nil
}

func (s *OrganizationService) GetOrganization(orgUrn string) (*store.Organization, error) {
	org, err := s.store.GetByUrn(orgUrn)
	if err != nil {
		// Try by name if URN lookup fails
		if strings.Contains(err.Error(), "not found") {
			orgByName, nameErr := s.store.GetByName(orgUrn)
			if nameErr != nil {
				return nil, fmt.Errorf("organization not found: %s", orgUrn)
			}
			return orgByName, nil
		}
		return nil, err
	}
	return org, nil
}

func (s *OrganizationService) ListOrganizations(page, pageSize int) (*ListOrganizationsResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 25
	}

	offset := (page - 1) * pageSize
	orgs, total, err := s.store.List(pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list organizations: %w", err)
	}

	return &ListOrganizationsResponse{
		Organizations: orgs,
		Total:         total,
		Page:          page,
		PageSize:      pageSize,
	}, nil
}

func (s *OrganizationService) UpdateOrganization(orgUrn string, req *UpdateOrganizationRequest) (*store.Organization, error) {
	org, err := s.GetOrganization(orgUrn)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.DisplayName != nil {
		org.DisplayName = *req.DisplayName
	}
	if req.Description != nil {
		org.Description = *req.Description
	}
	if req.IsEnabled != nil {
		org.IsEnabled = *req.IsEnabled
	}
	if req.CanManageOrgs != nil {
		org.CanManageOrgs = *req.CanManageOrgs
	}
	if req.CanPublish != nil {
		org.CanPublish = *req.CanPublish
	}

	if err := s.store.Update(org); err != nil {
		return nil, fmt.Errorf("failed to update organization: %w", err)
	}

	s.logger.Info("Organization updated",
		zap.String("orgUrn", org.OrgUrn),
		zap.String("name", org.Name),
	)

	return org, nil
}

func (s *OrganizationService) DeleteOrganization(orgUrn string) error {
	// Verify organization exists and get the actual org
	org, err := s.GetOrganization(orgUrn)
	if err != nil {
		return err
	}

	// Use the actual org URN for deletion
	if err := s.store.Delete(org.OrgUrn); err != nil {
		return fmt.Errorf("failed to delete organization: %w", err)
	}

	s.logger.Info("Organization deleted",
		zap.String("orgUrn", org.OrgUrn),
		zap.String("name", org.Name),
	)

	return nil
}

func (s *OrganizationService) DeleteOrganizationByName(name string) error {
	// Get organization by name first
	org, err := s.store.GetByName(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return fmt.Errorf("organization not found")
		}
		return fmt.Errorf("failed to get organization: %w", err)
	}

	// Delete using the URN
	if err := s.store.Delete(org.OrgUrn); err != nil {
		return fmt.Errorf("failed to delete organization: %w", err)
	}

	s.logger.Info("Organization deleted by name",
		zap.String("orgUrn", org.OrgUrn),
		zap.String("name", org.Name),
	)

	return nil
}

func (s *OrganizationService) UpdateOIDCSettings(orgUrn string, req *UpdateOIDCRequest) (*store.Organization, error) {
	org, err := s.GetOrganization(orgUrn)
	if err != nil {
		return nil, err
	}

	// Update OIDC fields if provided
	if req.Enabled != nil {
		org.OidcEnabled = *req.Enabled
	}
	if req.Issuer != nil {
		org.OidcIssuer = *req.Issuer
	}
	if req.ClientID != nil {
		org.OidcClientID = *req.ClientID
	}
	if req.ClientSecret != nil {
		org.OidcClientSecret = *req.ClientSecret
	}
	if req.JWKSUri != nil {
		org.OidcJWKSUri = *req.JWKSUri
	}
	if req.Scopes != nil {
		org.OidcScopes = *req.Scopes
	}

	if err := s.store.Update(org); err != nil {
		return nil, fmt.Errorf("failed to update OIDC settings: %w", err)
	}

	s.logger.Info("OIDC settings updated",
		zap.String("orgUrn", org.OrgUrn),
		zap.Bool("enabled", org.OidcEnabled),
	)

	return org, nil
}

func (s *OrganizationService) GetOIDCSettings(orgUrn string) (map[string]interface{}, error) {
	org, err := s.GetOrganization(orgUrn)
	if err != nil {
		return nil, err
	}

	return org.GetOIDCSettings(), nil
}