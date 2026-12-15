package httpapi

import "net/http"

// Limits is a workspace's limits and live use.
type Limits struct{ *server }

// Show returns the limits report.
func (h Limits) Show(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	resp, err := h.svc.Limits(r.Context(), org)
	h.respond(w, http.StatusOK, resp, err)
}
