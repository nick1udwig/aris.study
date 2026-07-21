package arisstudy

import "net/http"

func (api httpAPI) adminLaunchReadiness(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var request LaunchReadinessRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	report, err := api.service.LaunchReadiness(request)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}
