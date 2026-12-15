package httpapi

import (
	"net/http"

	"github.com/harlew-dev/lewbox/internal/service"
)

// Sandboxes are the mirrored sandboxes in a workspace's region.
type Sandboxes struct{ *server }

// Index lists mirrored sandboxes across every workspace, for an instance
// admin.
func (h Sandboxes) Index(w http.ResponseWriter, r *http.Request) {
	h.list(w, r, "")
}

// Workspace lists the named workspace's mirrored sandboxes.
func (h Sandboxes) Workspace(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	h.list(w, r, org)
}

func (h Sandboxes) list(w http.ResponseWriter, r *http.Request, org string) {
	query := r.URL.Query()
	resp, err := h.svc.ListSandboxes(r.Context(), service.ListSandboxesRequest{
		ListQuery:    listQuery(query),
		Region:       query.Get("region"),
		Status:       query.Get("status"),
		Org:          org,
		Organization: query.Get("organization"),
	})
	h.respond(w, http.StatusOK, resp, err)
}

// Stop stops a sandbox on its cluster, across every workspace for an admin.
func (h Sandboxes) Stop(w http.ResponseWriter, r *http.Request) {
	h.stop(w, r, "")
}

// StopWorkspace stops a sandbox in the named workspace.
func (h Sandboxes) StopWorkspace(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	h.stop(w, r, org)
}

func (h Sandboxes) stop(w http.ResponseWriter, r *http.Request, org string) {
	resp, err := h.svc.StopSandbox(r.Context(), r.PathValue("sandbox"), service.RegionScope{
		Region: r.URL.Query().Get("region"),
		Org:    org,
	})
	h.respond(w, http.StatusOK, resp, err)
}

// Destroy deletes a sandbox on its cluster, across every workspace for an
// admin.
func (h Sandboxes) Destroy(w http.ResponseWriter, r *http.Request) {
	h.destroy(w, r, "")
}

// DestroyWorkspace deletes a sandbox in the named workspace.
func (h Sandboxes) DestroyWorkspace(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	h.destroy(w, r, org)
}

func (h Sandboxes) destroy(w http.ResponseWriter, r *http.Request, org string) {
	_, err := h.svc.DeleteSandbox(r.Context(), r.PathValue("sandbox"), service.RegionScope{
		Region: r.URL.Query().Get("region"),
		Org:    org,
	})
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	writeNoContent(w)
}
