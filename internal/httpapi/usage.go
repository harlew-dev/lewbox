package httpapi

import (
	"net/http"

	"github.com/harlew-dev/lewbox/internal/service"
)

// Usage is a workspace's metered compute.
type Usage struct{ *server }

// Show returns usage across every workspace, for an instance admin.
func (h Usage) Show(w http.ResponseWriter, r *http.Request) {
	h.show(w, r, "")
}

// Workspace returns the named workspace's usage.
func (h Usage) Workspace(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	h.show(w, r, org)
}

func (h Usage) show(w http.ResponseWriter, r *http.Request, org string) {
	resp, err := h.svc.Usage(r.Context(), service.UsageRequest{
		From:        r.URL.Query().Get("from"),
		To:          r.URL.Query().Get("to"),
		Granularity: r.URL.Query().Get("granularity"),
		Org:         org,
	})
	h.respond(w, http.StatusOK, resp, err)
}
