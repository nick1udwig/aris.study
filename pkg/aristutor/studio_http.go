package aristutor

import "net/http"

func (api httpAPI) studioIntervention(w http.ResponseWriter, r *http.Request, learnerID, attemptID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var request StudioInterventionRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	result, err := api.service.RunStudioIntervention(r.Context(), learnerID, attemptID, request)
	if err != nil {
		writeError(w, err)
		return
	}
	result.Attempt = learnerFacingAttempt(result.Attempt)
	writeJSON(w, http.StatusOK, result)
}
