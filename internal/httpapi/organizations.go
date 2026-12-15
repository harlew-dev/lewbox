package httpapi

import (
	"net/http"

	"github.com/harlew-dev/lewbox/internal/service"
)

// Organizations are the tenants (workspaces). {organization} is an ID or
// slug.
type Organizations struct{ *server }

// Index lists organizations.
func (h Organizations) Index(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	resp, err := h.svc.ListOrganizations(r.Context(), service.ListOrganizationsRequest{
		ListQuery: listQuery(query),
		User:      query.Get("user"),
		Status:    query.Get("status"),
		Region:    query.Get("region"),
		Plan:      query.Get("plan"),
	})
	h.respond(w, http.StatusOK, resp, err)
}

// Store creates an organization.
func (h Organizations) Store(w http.ResponseWriter, r *http.Request) {
	var req service.CreateOrganizationRequest
	if err := h.decode(w, r, &req); err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	resp, err := h.svc.CreateOrganization(r.Context(), req)
	h.respond(w, http.StatusCreated, resp, err)
}

// Show returns one organization.
func (h Organizations) Show(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	resp, err := h.svc.GetOrganization(r.Context(), org)
	h.respond(w, http.StatusOK, resp, err)
}

// Update renames, suspends or restores an organization.
func (h Organizations) Update(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	var req service.UpdateOrganizationRequest
	if err := h.decode(w, r, &req); err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	resp, err := h.svc.UpdateOrganization(r.Context(), org, req)
	h.respond(w, http.StatusOK, resp, err)
}
