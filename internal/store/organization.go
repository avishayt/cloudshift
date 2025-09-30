package store

import (
	"fmt"

	"gorm.io/gorm"
)

type OrganizationStore struct {
	db *gorm.DB
}

func NewOrganizationStore(db *gorm.DB) *OrganizationStore {
	return &OrganizationStore{db: db}
}

func (s *OrganizationStore) Create(org *Organization) error {
	if err := s.db.Create(org).Error; err != nil {
		return fmt.Errorf("failed to create organization: %w", err)
	}
	return nil
}

func (s *OrganizationStore) GetByUrn(orgUrn string) (*Organization, error) {
	var org Organization
	if err := s.db.Where("org_urn = ?", orgUrn).First(&org).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("organization not found: %s", orgUrn)
		}
		return nil, fmt.Errorf("failed to get organization: %w", err)
	}
	return &org, nil
}

func (s *OrganizationStore) GetByName(name string) (*Organization, error) {
	var org Organization
	if err := s.db.Where("name = ?", name).First(&org).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("organization not found: %s", name)
		}
		return nil, fmt.Errorf("failed to get organization: %w", err)
	}
	return &org, nil
}

func (s *OrganizationStore) List(limit, offset int) ([]*Organization, int64, error) {
	var orgs []*Organization
	var total int64

	// Count total records
	if err := s.db.Model(&Organization{}).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count organizations: %w", err)
	}

	// Get paginated results
	query := s.db.Limit(limit).Offset(offset)
	if err := query.Find(&orgs).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list organizations: %w", err)
	}

	return orgs, total, nil
}

func (s *OrganizationStore) Update(org *Organization) error {
	if err := s.db.Save(org).Error; err != nil {
		return fmt.Errorf("failed to update organization: %w", err)
	}
	return nil
}

func (s *OrganizationStore) Delete(orgUrn string) error {
	result := s.db.Where("org_urn = ?", orgUrn).Delete(&Organization{})
	if result.Error != nil {
		return fmt.Errorf("failed to delete organization: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("organization not found: %s", orgUrn)
	}
	return nil
}

func (s *OrganizationStore) Exists(name string) (bool, error) {
	var count int64
	if err := s.db.Model(&Organization{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check organization existence: %w", err)
	}
	return count > 0, nil
}