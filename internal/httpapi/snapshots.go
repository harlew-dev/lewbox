package httpapi

import (
	"net/http"

	"github.com/harlew-dev/lewbox/internal/service"
)

// Snapshots are a workspace's snapshots and archived sandboxes, in one list.
type Snapshots struct{ *server }

// Index lists snapshots across every workspace, for an instance admin.
func (h Snapshots) Index(w http.ResponseWriter, r *http.Request) {
	h.list(w, r, "")
}

// Workspace lists the named workspace's snapshots.
func (h Snapshots) Workspace(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	h.list(w, r, org)
}

func (h Snapshots) list(w http.ResponseWriter, r *http.Request, org string) {
	query := r.URL.Query()
	resp, err := h.svc.ListSnapshots(r.Context(), service.ListSnapshotsRequest{
		ListQuery:    listQuery(query),
		Region:       query.Get("region"),
		Org:          org,
		Organization: query.Get("organization"),
		Kind:         query.Get("kind"),
		Status:       query.Get("status"),
		Summary:      query.Get("summary"),
	})
	h.respond(w, http.StatusOK, resp, err)
}

// Destroy deletes a snapshot on its cluster, across every workspace for an
// admin. {snapshot} is its name, which is unique per workspace.
func (h Snapshots) Destroy(w http.ResponseWriter, r *http.Request) {
	h.destroy(w, r, "")
}

// DestroyWorkspace deletes a snapshot in the named workspace.
func (h Snapshots) DestroyWorkspace(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	h.destroy(w, r, org)
}

func (h Snapshots) destroy(w http.ResponseWriter, r *http.Request, org string) {
	_, err := h.svc.DeleteSnapshot(r.Context(), r.PathValue("snapshot"), service.RegionScope{
		Region: r.URL.Query().Get("region"),
		Org:    org,
	})
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	writeNoContent(w)
}
