package httpapi

import (
	"net/http"

	"github.com/harlew-dev/lewbox/internal/service"
)

// Archives are stopped sandboxes kept in a cluster's bucket. Their IDs are
// unique, so only the organization is chosen. The list is part of
// GET /v0/snapshots, where their kind is "archive".
type Archives struct{ *server }

// Show returns one archive across every workspace, for an instance admin.
func (h Archives) Show(w http.ResponseWriter, r *http.Request) {
	h.show(w, r, "")
}

// ShowWorkspace returns one archive in the named workspace.
func (h Archives) ShowWorkspace(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	h.show(w, r, org)
}

func (h Archives) show(w http.ResponseWriter, r *http.Request, org string) {
	resp, err := h.svc.GetArchive(r.Context(), r.PathValue("archive"), service.RegionScope{
		Org: org,
	})
	h.respond(w, http.StatusOK, resp, err)
}

// Restore creates a new sandbox from an archive across every workspace, for
// an instance admin.
func (h Archives) Restore(w http.ResponseWriter, r *http.Request) {
	h.restore(w, r, "")
}

// RestoreWorkspace creates a new sandbox from an archive in the named
// workspace.
func (h Archives) RestoreWorkspace(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	h.restore(w, r, org)
}

func (h Archives) restore(w http.ResponseWriter, r *http.Request, org string) {
	resp, err := h.svc.RestoreArchive(r.Context(), r.PathValue("archive"), service.RegionScope{
		Org: org,
	})
	h.respond(w, http.StatusOK, resp, err)
}

// Destroy removes an archive across every workspace, for an instance admin.
func (h Archives) Destroy(w http.ResponseWriter, r *http.Request) {
	h.destroy(w, r, "")
}

// DestroyWorkspace removes an archive in the named workspace.
func (h Archives) DestroyWorkspace(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	h.destroy(w, r, org)
}

func (h Archives) destroy(w http.ResponseWriter, r *http.Request, org string) {
	_, err := h.svc.DeleteArchive(r.Context(), r.PathValue("archive"), service.RegionScope{
		Org: org,
	})
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	writeNoContent(w)
}
