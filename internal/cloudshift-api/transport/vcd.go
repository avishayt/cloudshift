package transport

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/cloudshift/cloudshift/internal/cloudshift-api/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type VCDHandler struct {
	logger     *zap.Logger
	orgService *service.OrganizationService
}

func NewVCDHandler(logger *zap.Logger, orgService *service.OrganizationService) *VCDHandler {
	return &VCDHandler{
		logger:     logger,
		orgService: orgService,
	}
}

type APIVersions struct {
	XMLName  xml.Name     `xml:"SupportedVersions"`
	Xmlns    string       `xml:"xmlns,attr"`
	Versions []APIVersion `xml:"VersionInfo"`
}

type APIVersion struct {
	Version          string             `xml:"Version"`
	LoginURL         string             `xml:"LoginUrl"`
	MediaTypeMapping []MediaTypeMapping `xml:"MediaTypeMapping>MediaTypeMapping"`
}

type MediaTypeMapping struct {
	MediaType      string `xml:"MediaType"`
	SchemaLocation string `xml:"SchemaLocation"`
}

func (h *VCDHandler) GetAPIVersions(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	versions := APIVersions{
		Xmlns: "http://www.vmware.com/vcloud/versions",
		Versions: []APIVersion{
			{
				Version:  "37.0",
				LoginURL: baseURL + "/api/sessions",
				MediaTypeMapping: []MediaTypeMapping{
					{
						MediaType:      "application/vnd.vmware.vcloud.session+xml;version=37.0",
						SchemaLocation: baseURL + "/api/schemas/versioning/session.xsd",
					},
					{
						MediaType:      "application/vnd.vmware.vcloud.orgList+xml;version=37.0",
						SchemaLocation: baseURL + "/api/schemas/versioning/orgList.xsd",
					},
				},
			},
			{
				Version:  "36.0",
				LoginURL: baseURL + "/api/sessions",
				MediaTypeMapping: []MediaTypeMapping{
					{
						MediaType:      "application/vnd.vmware.vcloud.session+xml;version=36.0",
						SchemaLocation: baseURL + "/api/schemas/versioning/session.xsd",
					},
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/vnd.vmware.vcloud.api.versions+xml")

	xmlData, err := xml.MarshalIndent(versions, "", "  ")
	if err != nil {
		h.logger.Error("Failed to marshal XML", zap.Error(err))
		render.Status(r, http.StatusInternalServerError)
		return
	}

	// Content-Length is set automatically by Go
	w.Write([]byte(xml.Header))
	w.Write(xmlData)
}

type SessionRequest struct {
	Username string `json:"username" xml:"username"`
	Password string `json:"password" xml:"password"`
}

type SessionResponse struct {
	XMLName xml.Name `xml:"Session"`
	Xmlns   string   `xml:"xmlns,attr"`
	User    string   `xml:"user,attr"`
	Org     string   `xml:"org,attr"`
	Type    string   `xml:"type,attr"`
	Href    string   `xml:"href,attr"`
	Links   []Link   `xml:"Link"`
}

type Link struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
	Type string `xml:"type,attr"`
}

type Organization struct {
	Name string `xml:"name,attr" json:"name"`
	Href string `xml:"href,attr" json:"href"`
	Type string `xml:"type,attr" json:"type"`
}

func (h *VCDHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	// VCD CLI sends credentials via Basic Auth
	// For now, accept any credentials and return a mock session
	// In real implementation, you'd validate the Authorization header

	session := SessionResponse{
		Xmlns: "http://www.vmware.com/vcloud/v1.5",
		User:  "admin",
		Org:   "system",
		Type:  "application/vnd.vmware.vcloud.session+xml",
		Href:  baseURL + "/api/session",
		Links: []Link{
			{
				Rel:  "down",
				Href: baseURL + "/api/org/",
				Type: "application/vnd.vmware.vcloud.orgList+xml",
			},
			{
				Rel:  "down",
				Href: baseURL + "/api/org/system",
				Type: "application/vnd.vmware.vcloud.org+xml",
			},
			{
				Rel:  "down",
				Href: baseURL + "/api/admin/",
				Type: "application/vnd.vmware.admin.vcloud+xml",
			},
			{
				Rel:  "add",
				Href: baseURL + "/api/admin/orgs",
				Type: "application/vnd.vmware.admin.organization+xml",
			},
		},
	}

	// Set the authorization header for the CLI
	w.Header().Set("X-VMWARE-VCLOUD-ACCESS-TOKEN", "mock-auth-token-123")
	w.Header().Set("Content-Type", "application/vnd.vmware.vcloud.session+xml")

	w.WriteHeader(http.StatusCreated)

	xmlData, err := xml.MarshalIndent(session, "", "  ")
	if err != nil {
		h.logger.Error("Failed to marshal session XML", zap.Error(err))
		render.Status(r, http.StatusInternalServerError)
		return
	}

	w.Write([]byte(xml.Header))
	w.Write(xmlData)
}

func (h *VCDHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	// Mock session deletion - always succeed
	w.WriteHeader(http.StatusNoContent)
}

func (h *VCDHandler) CreateCloudAPISession(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	// Generate UUIDs for session, user, and org
	sessionID := uuid.New().String()
	userID := uuid.New().String()
	orgID := uuid.New().String()

	// CloudAPI session response with proper VCD structure
	sessionResponse := map[string]interface{}{
		"id":   sessionID,
		"href": baseURL + "/cloudapi/1.0.0/sessions/current",
		"type": "application/json",
		"user": map[string]interface{}{
			"name": "admin@system",
			"id":   "urn:vcloud:user:" + userID,
			"href": baseURL + "/cloudapi/1.0.0/users/urn:vcloud:user:" + userID,
		},
		"org": map[string]interface{}{
			"name": "system",
			"id":   "urn:vcloud:org:" + orgID,
			"href": baseURL + "/cloudapi/1.0.0/orgs/urn:vcloud:org:" + orgID,
		},
		"roles":      []string{"System Administrator"},
		"apiVersion": "36.0",
		"location":   baseURL + "/cloudapi/1.0.0/",
		"links": []map[string]string{
			{
				"rel":  "down",
				"href": baseURL + "/cloudapi/1.0.0/entities",
				"type": "application/json",
			},
		},
	}

	// Generate a JWT-like token (mock for now)
	jwtToken := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJhZG1pbkBzeXN0ZW0iLCJvcmciOiJzeXN0ZW0iLCJpYXQiOjE1MTYyMzkwMjJ9.mock-jwt-signature"

	// Generate request ID for VCD CLI tracking
	requestID := uuid.New().String()

	// Set headers required by VCD CLI
	w.Header().Set("X-VMWARE-VCLOUD-ACCESS-TOKEN", jwtToken)
	w.Header().Set("X-VMWARE-VCLOUD-REQUEST-ID", requestID)
	w.Header().Set("Content-Type", "application/json")

	// VCD CLI expects 200 OK, not 201 Created
	w.WriteHeader(http.StatusOK)
	render.JSON(w, r, sessionResponse)
}

func (h *VCDHandler) CreateProviderSession(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	// Generate UUIDs for session, user, and org
	sessionID := uuid.New().String()
	userID := uuid.New().String()
	orgID := uuid.New().String()

	// CloudAPI session response with proper VCD structure
	sessionResponse := map[string]interface{}{
		"id":   sessionID,
		"href": baseURL + "/cloudapi/1.0.0/sessions/current",
		"type": "application/json",
		"user": map[string]interface{}{
			"name": "admin@system",
			"id":   "urn:vcloud:user:" + userID,
			"href": baseURL + "/cloudapi/1.0.0/users/urn:vcloud:user:" + userID,
		},
		"org": map[string]interface{}{
			"name": "system",
			"id":   "urn:vcloud:org:" + orgID,
			"href": baseURL + "/cloudapi/1.0.0/orgs/urn:vcloud:org:" + orgID,
		},
		"roles":      []string{"System Administrator"},
		"apiVersion": "36.0",
		"location":   baseURL + "/cloudapi/1.0.0/",
		"links": []map[string]string{
			{
				"rel":  "down",
				"href": baseURL + "/cloudapi/1.0.0/entities",
				"type": "application/json",
			},
		},
	}

	// Generate a JWT-like token (mock for now)
	jwtToken := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJhZG1pbkBzeXN0ZW0iLCJvcmciOiJzeXN0ZW0iLCJpYXQiOjE1MTYyMzkwMjJ9.mock-jwt-signature"

	// Generate request ID for VCD CLI tracking
	requestID := uuid.New().String()

	// Set headers required by VCD CLI
	w.Header().Set("X-VMWARE-VCLOUD-ACCESS-TOKEN", jwtToken)
	w.Header().Set("X-VMWARE-VCLOUD-REQUEST-ID", requestID)
	w.Header().Set("Content-Type", "application/json")

	// VCD CLI expects 200 OK, not 201 Created
	w.WriteHeader(http.StatusOK)
	render.JSON(w, r, sessionResponse)
}

func (h *VCDHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	session := SessionResponse{
		Xmlns: "http://www.vmware.com/vcloud/v1.5",
		User:  "admin",
		Org:   "system",
		Type:  "application/vnd.vmware.vcloud.session+xml",
		Href:  baseURL + "/api/session",
		Links: []Link{
			{
				Rel:  "down",
				Href: baseURL + "/api/org/",
				Type: "application/vnd.vmware.vcloud.orgList+xml",
			},
			{
				Rel:  "down",
				Href: baseURL + "/api/org/system",
				Type: "application/vnd.vmware.vcloud.org+xml",
			},
			{
				Rel:  "down",
				Href: baseURL + "/api/admin/",
				Type: "application/vnd.vmware.admin.vcloud+xml",
			},
			{
				Rel:  "add",
				Href: baseURL + "/api/admin/orgs",
				Type: "application/vnd.vmware.admin.organization+xml",
			},
		},
	}

	w.Header().Set("Content-Type", "application/vnd.vmware.vcloud.session+xml")

	xmlData, err := xml.MarshalIndent(session, "", "  ")
	if err != nil {
		h.logger.Error("Failed to marshal session XML", zap.Error(err))
		render.Status(r, http.StatusInternalServerError)
		return
	}

	w.Write([]byte(xml.Header))
	w.Write(xmlData)
}

func (h *VCDHandler) GetCurrentSession(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	// Generate UUIDs for session, user, and org
	sessionID := uuid.New().String()
	userID := uuid.New().String()
	orgID := uuid.New().String()

	// CloudAPI current session response
	sessionResponse := map[string]interface{}{
		"id":   sessionID,
		"href": baseURL + "/cloudapi/1.0.0/sessions/current",
		"type": "application/json",
		"user": map[string]interface{}{
			"name": "admin@system",
			"id":   "urn:vcloud:user:" + userID,
			"href": baseURL + "/cloudapi/1.0.0/users/urn:vcloud:user:" + userID,
		},
		"org": map[string]interface{}{
			"name": "system",
			"id":   "urn:vcloud:org:" + orgID,
			"href": baseURL + "/cloudapi/1.0.0/orgs/urn:vcloud:org:" + orgID,
		},
		"roles":      []string{"System Administrator"},
		"apiVersion": "36.0",
		"location":   baseURL + "/cloudapi/1.0.0/",
		"links": []map[string]string{
			{
				"rel":  "down",
				"href": baseURL + "/cloudapi/1.0.0/entities",
				"type": "application/json",
			},
		},
	}

	// Generate request ID for VCD CLI tracking
	requestID := uuid.New().String()

	// Set headers
	w.Header().Set("X-VMWARE-VCLOUD-REQUEST-ID", requestID)
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)
	render.JSON(w, r, sessionResponse)
}

func (h *VCDHandler) GetEntities(w http.ResponseWriter, r *http.Request) {
	// CloudAPI entities endpoint - stub for now
	entitiesResponse := map[string]interface{}{
		"resultTotal": 0,
		"pageCount":   0,
		"page":        1,
		"pageSize":    25,
		"values":      []interface{}{},
	}

	// Generate request ID for VCD CLI tracking
	requestID := uuid.New().String()

	w.Header().Set("X-VMWARE-VCLOUD-REQUEST-ID", requestID)
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)
	render.JSON(w, r, entitiesResponse)
}

func (h *VCDHandler) GetLegacyOrgList(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	// Fetch organizations from database
	orgResponse, err := h.orgService.ListOrganizations(1, 100) // Get up to 100 orgs for VCD compatibility
	if err != nil {
		h.logger.Error("Failed to fetch organizations for legacy org list", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Build XML response
	var orgElements []string
	for _, org := range orgResponse.Organizations {
		orgElement := fmt.Sprintf(`	<Org name="%s" href="%s/api/org/%s" type="application/vnd.vmware.vcloud.org+xml" />`,
			org.Name, baseURL, org.Name)
		orgElements = append(orgElements, orgElement)
	}

	// If no organizations exist, include the default system org
	if len(orgElements) == 0 {
		orgElements = append(orgElements, fmt.Sprintf(`	<Org name="system" href="%s/api/org/system" type="application/vnd.vmware.vcloud.org+xml" />`, baseURL))
	}

	orgListXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<OrgList xmlns="http://www.vmware.com/vcloud/v1.5" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
%s
</OrgList>`, strings.Join(orgElements, "\n"))

	w.Header().Set("Content-Type", "application/vnd.vmware.vcloud.orgList+xml")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(orgListXML))
}

func (h *VCDHandler) GetLegacyOrg(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	// Get organization name from URL path
	orgName := chi.URLParam(r, "orgName")
	if orgName == "" {
		h.logger.Error("Organization name missing from URL")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Legacy VCD XML organization detail response
	orgXML := `<?xml version="1.0" encoding="UTF-8"?>
<Org xmlns="http://www.vmware.com/vcloud/v1.5" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
     name="` + orgName + `"
     href="` + baseURL + `/api/org/` + orgName + `"
     type="application/vnd.vmware.vcloud.org+xml"
     id="urn:vcloud:org:` + uuid.New().String() + `">
	<Description>` + orgName + ` organization</Description>
	<FullName>` + orgName + ` Organization</FullName>
	<IsEnabled>true</IsEnabled>
	<Link rel="down" href="` + baseURL + `/api/org/` + orgName + `/catalog/" type="application/vnd.vmware.vcloud.query.records+xml" />
	<Link rel="down" href="` + baseURL + `/api/org/` + orgName + `/vdcs/query" type="application/vnd.vmware.vcloud.query.records+xml" />
	<Link rel="edit" href="` + baseURL + `/api/org/` + orgName + `" type="application/vnd.vmware.vcloud.org+xml" />
	<Link rel="remove" href="` + baseURL + `/api/org/` + orgName + `" />
</Org>`

	w.Header().Set("Content-Type", "application/vnd.vmware.vcloud.org+xml")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(orgXML))
}

func (h *VCDHandler) GetOrgVDCQuery(w http.ResponseWriter, r *http.Request) {
	// Return empty VDC query result for now
	vdcQueryXML := `<?xml version="1.0" encoding="UTF-8"?>
<QueryResultRecords xmlns="http://www.vmware.com/vcloud/v1.5" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
	<total>0</total>
	<pageSize>25</pageSize>
	<page>1</page>
</QueryResultRecords>`

	w.Header().Set("Content-Type", "application/vnd.vmware.vcloud.query.records+xml")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(vdcQueryXML))
}

func (h *VCDHandler) GetAdminAPI(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	// VCD Admin API response - this is what VCD CLI checks for admin permissions
	adminXML := `<?xml version="1.0" encoding="UTF-8"?>
<VCloud xmlns="http://www.vmware.com/vcloud/v1.5" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
	<Link rel="down" href="` + baseURL + `/api/admin/orgs" type="application/vnd.vmware.admin.organization+xml" />
	<Link rel="add" href="` + baseURL + `/api/admin/orgs" type="application/vnd.vmware.admin.organization+xml" />
	<Link rel="down" href="` + baseURL + `/api/admin/users" type="application/vnd.vmware.admin.user+xml" />
	<Link rel="down" href="` + baseURL + `/api/admin/groups" type="application/vnd.vmware.admin.group+xml" />
</VCloud>`

	w.Header().Set("Content-Type", "application/vnd.vmware.admin.vcloud+xml")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(adminXML))
}

func (h *VCDHandler) GetAdminOrgs(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	// Fetch organizations from database for admin view
	orgResponse, err := h.orgService.ListOrganizations(1, 100)
	if err != nil {
		h.logger.Error("Failed to fetch organizations for admin org list", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Build admin org XML response
	var orgElements []string
	for _, org := range orgResponse.Organizations {
		orgElement := fmt.Sprintf(`	<AdminOrg name="%s" href="%s/api/admin/org/%s" type="application/vnd.vmware.admin.organization+xml" />`,
			org.Name, baseURL, org.Name)
		orgElements = append(orgElements, orgElement)
	}

	// Default system org if none exist
	if len(orgElements) == 0 {
		orgElements = append(orgElements, fmt.Sprintf(`	<AdminOrg name="system" href="%s/api/admin/org/system" type="application/vnd.vmware.admin.organization+xml" />`, baseURL))
	}

	adminOrgListXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<AdminOrgList xmlns="http://www.vmware.com/vcloud/v1.5" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
	<Link rel="add" href="%s/api/admin/orgs" type="application/vnd.vmware.admin.organization+xml" />
%s
</AdminOrgList>`, baseURL, strings.Join(orgElements, "\n"))

	w.Header().Set("Content-Type", "application/vnd.vmware.admin.organization+xml")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(adminOrgListXML))
}

type AdminOrgRequest struct {
	XMLName     xml.Name `xml:"AdminOrg"`
	Name        string   `xml:"name,attr"`
	FullName    string   `xml:"FullName"`
	Description string   `xml:"Description"`
	IsEnabled   bool     `xml:"IsEnabled"`
}

type Task struct {
	XMLName       xml.Name `xml:"Task"`
	Xmlns         string   `xml:"xmlns,attr"`
	Name          string   `xml:"name,attr"`
	ID            string   `xml:"id,attr"`
	Href          string   `xml:"href,attr"`
	Type          string   `xml:"type,attr"`
	Status        string   `xml:"status,attr"`
	Operation     string   `xml:"operation,attr"`
	OperationName string   `xml:"operationName,attr"`
	StartTime     string   `xml:"startTime,attr"`
	EndTime       string   `xml:"endTime,attr"`
	Description   string   `xml:"Description"`
	User          TaskUser `xml:"User"`
	Organization  TaskOrg  `xml:"Organization"`
}

type TaskUser struct {
	Href string `xml:"href,attr"`
	Name string `xml:"name,attr"`
	Type string `xml:"type,attr"`
}

type TaskOrg struct {
	Href string `xml:"href,attr"`
	Name string `xml:"name,attr"`
	Type string `xml:"type,attr"`
}

func (h *VCDHandler) CreateAdminOrg(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	// Parse XML request body
	var orgRequest AdminOrgRequest
	if err := xml.NewDecoder(r.Body).Decode(&orgRequest); err != nil {
		h.logger.Error("Failed to parse admin org creation request", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Create organization using service layer
	createRequest := &service.CreateOrganizationRequest{
		Name:        orgRequest.Name,
		DisplayName: orgRequest.FullName,
		Description: orgRequest.Description,
		IsEnabled:   &orgRequest.IsEnabled,
	}

	org, err := h.orgService.CreateOrganization(createRequest)
	if err != nil {
		h.logger.Error("Failed to create organization via admin API", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Return VCD-compatible admin org XML response
	adminOrgXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<AdminOrg xmlns="http://www.vmware.com/vcloud/v1.5" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
          name="%s"
          href="%s/api/admin/org/%s"
          type="application/vnd.vmware.admin.organization+xml"
          id="%s">
	<Description>%s</Description>
	<FullName>%s</FullName>
	<IsEnabled>%t</IsEnabled>
	<Link rel="edit" href="%s/api/admin/org/%s" type="application/vnd.vmware.admin.organization+xml" />
	<Link rel="remove" href="%s/api/admin/org/%s" />
	<Link rel="down" href="%s/api/admin/org/%s/catalog/" type="application/vnd.vmware.vcloud.query.records+xml" />
</AdminOrg>`,
		org.Name, baseURL, org.Name, org.OrgUrn,
		org.Description, org.DisplayName, org.IsEnabled,
		baseURL, org.Name, baseURL, org.Name, baseURL, org.Name)

	w.Header().Set("Content-Type", "application/vnd.vmware.admin.organization+xml")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(adminOrgXML))
}

func (h *VCDHandler) DeleteAdminOrg(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	// Get organization name from URL path
	orgName := chi.URLParam(r, "orgName")
	if orgName == "" {
		h.logger.Error("Organization name missing from URL")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Delete organization using service layer
	err := h.orgService.DeleteOrganizationByName(orgName)
	if err != nil {
		h.logger.Error("Failed to delete organization via admin API", zap.String("orgName", orgName), zap.Error(err))
		if err.Error() == "organization not found" {
			w.WriteHeader(http.StatusNotFound)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	// Generate task ID and timestamps
	taskID := uuid.New().String()
	now := time.Now().UTC()
	startTime := now.Format(time.RFC3339)
	endTime := now.Add(1 * time.Second).Format(time.RFC3339) // Simulate brief execution time

	// Create VCD Task XML response
	task := Task{
		Xmlns:         "http://www.vmware.com/vcloud/v1.5",
		Name:          "deleteOrganization",
		ID:            "urn:vcloud:task:" + taskID,
		Href:          baseURL + "/api/task/" + taskID,
		Type:          "application/vnd.vmware.admin.task+xml",
		Status:        "success",
		Operation:     "Deleting Organization " + orgName,
		OperationName: "deleteOrganization",
		StartTime:     startTime,
		EndTime:       endTime,
		Description:   "Delete organization " + orgName,
		User: TaskUser{
			Href: baseURL + "/api/admin/user/admin",
			Name: "admin",
			Type: "application/vnd.vmware.admin.user+xml",
		},
		Organization: TaskOrg{
			Href: baseURL + "/api/admin/org/" + orgName,
			Name: orgName,
			Type: "application/vnd.vmware.admin.organization+xml",
		},
	}

	// Set proper VCD Task response headers
	w.Header().Set("Content-Type", "application/vnd.vmware.admin.task+xml")
	w.WriteHeader(http.StatusAccepted) // VCD uses 202 Accepted for task responses

	// Marshal and write the Task XML
	xmlData, err := xml.MarshalIndent(task, "", "  ")
	if err != nil {
		h.logger.Error("Failed to marshal task XML", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Write([]byte(xml.Header))
	w.Write(xmlData)
}

func (h *VCDHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	baseURL := getBaseURL(r)

	// Get task ID from URL path
	taskID := chi.URLParam(r, "taskId")
	if taskID == "" {
		h.logger.Error("Task ID missing from URL")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Generate current timestamp
	now := time.Now().UTC()
	startTime := now.Add(-5 * time.Second).Format(time.RFC3339) // Task started 5 seconds ago
	endTime := now.Format(time.RFC3339)                          // Task completed now

	// Create VCD Task XML response for completed task
	task := Task{
		Xmlns:         "http://www.vmware.com/vcloud/v1.5",
		Name:          "deleteOrganization",
		ID:            "urn:vcloud:task:" + taskID,
		Href:          baseURL + "/api/task/" + taskID,
		Type:          "application/vnd.vmware.admin.task+xml",
		Status:        "success",
		Operation:     "Deleted Organization",
		OperationName: "deleteOrganization",
		StartTime:     startTime,
		EndTime:       endTime,
		Description:   "Organization deletion completed successfully",
		User: TaskUser{
			Href: baseURL + "/api/admin/user/admin",
			Name: "admin",
			Type: "application/vnd.vmware.admin.user+xml",
		},
		Organization: TaskOrg{
			Href: baseURL + "/api/admin/org/system",
			Name: "system",
			Type: "application/vnd.vmware.admin.organization+xml",
		},
	}

	// Set proper VCD Task response headers
	w.Header().Set("Content-Type", "application/vnd.vmware.admin.task+xml")
	w.WriteHeader(http.StatusOK)

	// Marshal and write the Task XML
	xmlData, err := xml.MarshalIndent(task, "", "  ")
	if err != nil {
		h.logger.Error("Failed to marshal task XML", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Write([]byte(xml.Header))
	w.Write(xmlData)
}

func getBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}