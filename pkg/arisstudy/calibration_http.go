package arisstudy

import (
	"errors"
	"net/http"
	"strings"
)

func (api httpAPI) adminCalibrationCases(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cases, err := api.service.Store.CalibrationCases()
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"cases": cases})
	case http.MethodPost:
		var calibration AssessmentCalibrationCase
		if err := readJSON(r, &calibration); err != nil {
			writeError(w, err)
			return
		}
		published, err := api.service.PublishCalibrationCase(calibration)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, published)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api httpAPI) adminCalibrationCase(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/admin/calibration-cases/"))
	if len(parts) != 2 || parts[1] != "run" || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	run, err := api.service.RunCalibrationCase(r.Context(), ID(parts[0]))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (api httpAPI) adminCalibration(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	summary, err := api.service.CalibrationSummary(r.URL.Query().Get("assessor"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (api httpAPI) adminAssessmentEvaluation(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		report, err := api.service.AssessmentEvaluation(r.URL.Query().Get("assessor"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, report)
	case http.MethodPost:
		suite, err := api.service.RunAssessmentEvaluationSuite(r.Context())
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, suite)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api httpAPI) adminAssessment(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/admin/assessments/"))
	if len(parts) != 2 || parts[1] != "adjudicate" || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeAuthError(w, http.StatusUnauthorized, ErrUnauthenticated)
		return
	}
	if principal.ID == "" {
		writeError(w, errors.New("adjudicator identity is required"))
		return
	}
	var request AssessmentAdjudicationRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	job, err := api.service.AdjudicateAssessment(ID(parts[0]), request, principal.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, job)
}
