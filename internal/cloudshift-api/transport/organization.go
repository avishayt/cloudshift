package transport

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/cloudshift/cloudshift/internal/cloudshift-api/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"go.uber.org/zap"
)

type OrganizationHandler struct {
	orgService *service.OrganizationService
	logger     *zap.Logger
}

func NewOrganizationHandler(orgService *service.OrganizationService, logger *zap.Logger) *OrganizationHandler {
	return &OrganizationHandler{
		orgService: orgService,
		logger:     logger,
	}
}

func (h *OrganizationHandler) CreateOrganization(w http.ResponseWriter, r *http.Request) {
	var req service.CreateOrganizationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request", zap.Error(err))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Invalid request body"})
		return
	}

	org, err := h.orgService.CreateOrganization(&req)
	if err != nil {
		h.logger.Error("Failed to create organization", zap.Error(err))

		if err.Error() == "organization with name '"+req.Name+"' already exists" {
			render.Status(r, http.StatusConflict)
			render.JSON(w, r, map[string]string{"error": err.Error()})
			return
		}

		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "Failed to create organization"})
		return
	}

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, org)
}

func (h *OrganizationHandler) GetOrganization(w http.ResponseWriter, r *http.Request) {
	orgUrn := chi.URLParam(r, "orgUrn")
	if orgUrn == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Organization URN is required"})
		return
	}

	org, err := h.orgService.GetOrganization(orgUrn)
	if err != nil {
		h.logger.Error("Failed to get organization", zap.Error(err), zap.String("orgUrn", orgUrn))

		if err.Error() == "organization not found: "+orgUrn {
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{"error": "Organization not found"})
			return
		}

		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "Failed to get organization"})
		return
	}

	render.JSON(w, r, org)
}

func (h *OrganizationHandler) ListOrganizations(w http.ResponseWriter, r *http.Request) {
	page := 1
	pageSize := 25

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if pageSizeStr := r.URL.Query().Get("pageSize"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	response, err := h.orgService.ListOrganizations(page, pageSize)
	if err != nil {
		h.logger.Error("Failed to list organizations", zap.Error(err))
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "Failed to list organizations"})
		return
	}

	render.JSON(w, r, response)
}

func (h *OrganizationHandler) UpdateOrganization(w http.ResponseWriter, r *http.Request) {
	orgUrn := chi.URLParam(r, "orgUrn")
	if orgUrn == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Organization URN is required"})
		return
	}

	var req service.UpdateOrganizationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request", zap.Error(err))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Invalid request body"})
		return
	}

	org, err := h.orgService.UpdateOrganization(orgUrn, &req)
	if err != nil {
		h.logger.Error("Failed to update organization", zap.Error(err), zap.String("orgUrn", orgUrn))

		if err.Error() == "organization not found: "+orgUrn {
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{"error": "Organization not found"})
			return
		}

		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "Failed to update organization"})
		return
	}

	render.JSON(w, r, org)
}

func (h *OrganizationHandler) DeleteOrganization(w http.ResponseWriter, r *http.Request) {
	orgUrn := chi.URLParam(r, "orgUrn")
	if orgUrn == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Organization URN is required"})
		return
	}

	err := h.orgService.DeleteOrganization(orgUrn)
	if err != nil {
		h.logger.Error("Failed to delete organization", zap.Error(err), zap.String("orgUrn", orgUrn))

		if err.Error() == "organization not found: "+orgUrn {
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{"error": "Organization not found"})
			return
		}

		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "Failed to delete organization"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *OrganizationHandler) GetOIDCSettings(w http.ResponseWriter, r *http.Request) {
	orgUrn := chi.URLParam(r, "orgUrn")
	if orgUrn == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Organization URN is required"})
		return
	}

	settings, err := h.orgService.GetOIDCSettings(orgUrn)
	if err != nil {
		h.logger.Error("Failed to get OIDC settings", zap.Error(err), zap.String("orgUrn", orgUrn))

		if err.Error() == "organization not found: "+orgUrn {
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{"error": "Organization not found"})
			return
		}

		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "Failed to get OIDC settings"})
		return
	}

	render.JSON(w, r, settings)
}

func (h *OrganizationHandler) UpdateOIDCSettings(w http.ResponseWriter, r *http.Request) {
	orgUrn := chi.URLParam(r, "orgUrn")
	if orgUrn == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Organization URN is required"})
		return
	}

	var req service.UpdateOIDCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request", zap.Error(err))
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "Invalid request body"})
		return
	}

	org, err := h.orgService.UpdateOIDCSettings(orgUrn, &req)
	if err != nil {
		h.logger.Error("Failed to update OIDC settings", zap.Error(err), zap.String("orgUrn", orgUrn))

		if err.Error() == "organization not found: "+orgUrn {
			render.Status(r, http.StatusNotFound)
			render.JSON(w, r, map[string]string{"error": "Organization not found"})
			return
		}

		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "Failed to update OIDC settings"})
		return
	}

	render.JSON(w, r, org.GetOIDCSettings())
}