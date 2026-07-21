package arisstudy

import (
	"errors"
	"net/http"
	"strings"
)

func (api httpAPI) adminFreshItemJobs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		limit, err := queryInt(r, "limit")
		if err != nil {
			writeError(w, err)
			return
		}
		jobs, err := api.service.FreshItemJobs(FreshItemJobFilter{
			CourseID:     ID(strings.TrimSpace(r.URL.Query().Get("course"))),
			ReleaseID:    ID(strings.TrimSpace(r.URL.Query().Get("release"))),
			CapabilityID: ID(strings.TrimSpace(r.URL.Query().Get("capability"))),
			Status:       FreshItemJobStatus(strings.TrimSpace(r.URL.Query().Get("status"))),
			Limit:        limit,
		})
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"jobs": jobs})
	case http.MethodPost:
		var request RequestFreshItemJob
		if err := readJSON(r, &request); err != nil {
			writeError(w, err)
			return
		}
		principal, ok := PrincipalFromContext(r.Context())
		if !ok {
			writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
			return
		}
		request.Trigger = FreshItemTriggerAdmin
		request.RequestedBy = string(principal.ID)
		job, created, err := api.service.RequestFreshItems(request)
		if err != nil {
			writeError(w, err)
			return
		}
		status := http.StatusOK
		if created {
			status = http.StatusAccepted
		}
		writeJSON(w, status, job)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api httpAPI) adminFreshItemJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/admin/fresh-item-jobs/"))
	if len(parts) != 1 {
		http.NotFound(w, r)
		return
	}
	if parts[0] == "" {
		writeError(w, errors.New("fresh-item job id is required"))
		return
	}
	job, err := api.service.FreshItemJob(ID(parts[0]))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, job)
}
