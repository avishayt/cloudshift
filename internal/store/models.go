package store

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel provides common fields for all models
type BaseModel struct {
	ID        uint           `json:"-" gorm:"primaryKey"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// Organization represents a VCD organization
type Organization struct {
	BaseModel
	OrgUrn      string `json:"id" gorm:"not null;uniqueIndex;size:255"`
	Name        string `json:"name" gorm:"not null;uniqueIndex;size:128"`
	DisplayName string `json:"displayName" gorm:"not null;size:128"`
	Description string `json:"description" gorm:"size:256"`
	IsEnabled   bool   `json:"isEnabled" gorm:"default:true"`

	// Resource counters
	OrgVdcCount    int `json:"orgVdcCount" gorm:"default:0"`
	CatalogCount   int `json:"catalogCount" gorm:"default:0"`
	VappCount      int `json:"vappCount" gorm:"default:0"`
	RunningVMCount int `json:"runningVMCount" gorm:"default:0"`
	UserCount      int `json:"userCount" gorm:"default:0"`
	DiskCount      int `json:"diskCount" gorm:"default:0"`

	// Organization capabilities
	CanManageOrgs bool `json:"canManageOrgs" gorm:"default:false"`
	CanPublish    bool `json:"canPublish" gorm:"default:false"`

	// OIDC Configuration
	OidcEnabled      bool   `json:"oidcEnabled" gorm:"default:false"`
	OidcIssuer       string `json:"oidcIssuer" gorm:"size:512"`
	OidcClientID     string `json:"oidcClientId" gorm:"size:256"`
	OidcClientSecret string `json:"-" gorm:"size:512"`
	OidcJWKSUri      string `json:"oidcJwksUri" gorm:"size:512"`
	OidcScopes       string `json:"oidcScopes" gorm:"size:512;default:'openid profile email'"`

	// Keycloak realm information
	KeycloakRealmName string `json:"-" gorm:"size:128"`
}

// BeforeCreate hook to generate OrgUrn
func (o *Organization) BeforeCreate(tx *gorm.DB) error {
	if o.OrgUrn == "" {
		orgUUID := uuid.New()
		o.OrgUrn = "urn:vcloud:org:" + orgUUID.String()
	}
	if o.KeycloakRealmName == "" {
		o.KeycloakRealmName = o.Name
	}
	return nil
}

// GetOIDCSettings returns OIDC configuration (without secrets)
func (o *Organization) GetOIDCSettings() map[string]interface{} {
	return map[string]interface{}{
		"enabled":   o.OidcEnabled,
		"issuer":    o.OidcIssuer,
		"clientId":  o.OidcClientID,
		"jwksUri":   o.OidcJWKSUri,
		"scopes":    o.OidcScopes,
	}
}