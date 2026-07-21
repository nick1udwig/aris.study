package arisstudy

import "net/http"

func (api httpAPI) catalogSearch(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	result, err := api.service.SearchLearningCatalog(learnerID, r.URL.Query().Get("q"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
