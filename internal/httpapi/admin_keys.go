package httpapi

import (
	"net/http"

	"github.com/harlew-dev/lewbox/internal/service"
)

// AdminKeys are an organization's own API keys. {admin_key} is an ID or live
// name.
type AdminKeys struct{ *server }

// Index lists the workspace's admin keys.
func (h AdminKeys) Index(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	query := r.URL.Query()
	resp, err := h.svc.ListAdminKeys(r.Context(), service.ListAdminKeysRequest{
		ListQuery: listQuery(query),
		Org:       org,
		Status:    query.Get("status"),
	})
	h.respond(w, http.StatusOK, resp, err)
}

// Store creates an admin key and returns its token once.
func (h AdminKeys) Store(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	var req service.CreateAdminKeyRequest
	if err := h.decode(w, r, &req); err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	resp, err := h.svc.CreateAdminKey(r.Context(), org, req)
	h.respond(w, http.StatusCreated, resp, err)
}

// Destroy revokes an admin key.
func (h AdminKeys) Destroy(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	_, err = h.svc.RevokeAdminKey(r.Context(), org, r.PathValue("admin_key"))
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	writeNoContent(w)
}
