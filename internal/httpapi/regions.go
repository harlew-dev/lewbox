package httpapi

import "net/http"

// Regions are the clusters customers can use.
type Regions struct{ *server }

// Index lists regions for an all-workspace caller: instance admins get every
// ready region; a signed-in customer with no workspace chosen gets none.
func (h Regions) Index(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.ListRegions(r.Context(), "")
	h.respond(w, http.StatusOK, resp, err)
}

// Workspace lists regions for the named workspace. An instance admin still
// gets every ready region, after the workspace is checked to exist.
func (h Regions) Workspace(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	resp, err := h.svc.ListRegions(r.Context(), org)
	h.respond(w, http.StatusOK, resp, err)
}
