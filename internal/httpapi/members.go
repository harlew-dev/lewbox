package httpapi

import (
	"net/http"

	"github.com/harlew-dev/lewbox/internal/service"
)

// Members are accounts in an organization. {member} is a membership ID, an
// account ID or an email.
type Members struct{ *server }

// Index lists the workspace's members.
func (h Members) Index(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	query := r.URL.Query()
	resp, err := h.svc.ListMembers(r.Context(), service.ListMembersRequest{
		ListQuery: listQuery(query),
		Org:       org,
		Role:      query.Get("role"),
	})
	h.respond(w, http.StatusOK, resp, err)
}

// Store adds an account to the workspace.
func (h Members) Store(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	var req service.AddMemberRequest
	if err := h.decode(w, r, &req); err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	resp, err := h.svc.AddMember(r.Context(), org, req)
	h.respond(w, http.StatusCreated, resp, err)
}

// Update changes a member's role.
func (h Members) Update(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	var req service.SetMemberRoleRequest
	if err := h.decode(w, r, &req); err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	resp, err := h.svc.SetMemberRole(r.Context(), org, r.PathValue("member"), req)
	h.respond(w, http.StatusOK, resp, err)
}

// Destroy removes a member.
func (h Members) Destroy(w http.ResponseWriter, r *http.Request) {
	org, err := workspaceOrganization(r)
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	_, err = h.svc.RemoveMember(r.Context(), org, r.PathValue("member"))
	if err != nil {
		h.respond(w, 0, nil, err)
		return
	}
	writeNoContent(w)
}
