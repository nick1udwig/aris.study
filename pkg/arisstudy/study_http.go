package arisstudy

import (
	"net/http"
	"strings"
)

func (api httpAPI) adminStudies(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		studies, err := api.service.Store.LearningStudies()
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"studies": studies})
	case http.MethodPost:
		var study LearningStudy
		if err := readJSON(r, &study); err != nil {
			writeError(w, err)
			return
		}
		published, err := api.service.PublishLearningStudy(study)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, published)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api httpAPI) adminStudy(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/admin/studies/"))
	if r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	if len(parts) == 2 && parts[1] == "results" {
		result, err := api.service.LearningStudyResult(ID(parts[0]), r.URL.Query().Get("version"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, result)
		return
	}
	if len(parts) != 1 {
		http.NotFound(w, r)
		return
	}
	study, err := api.service.Store.LearningStudy(ID(parts[0]), r.URL.Query().Get("version"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, study)
}

func (api httpAPI) learnerStudies(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	participations, err := api.service.LearningStudyParticipations(learnerID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"participations": participations})
}

func (api httpAPI) assignLearnerStudy(w http.ResponseWriter, r *http.Request, learnerID, studyID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var request StudyAssignmentRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	participation, err := api.service.AssignLearningStudy(learnerID, studyID, request)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, participation)
}

func (api httpAPI) withdrawLearnerStudy(w http.ResponseWriter, r *http.Request, learnerID, studyID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var request StudyAssignmentRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	assignment, err := api.service.WithdrawLearningStudy(learnerID, studyID, request.Version)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, assignment)
}
