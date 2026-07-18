package aristutor

import "net/http"

func (api httpAPI) readingGuides(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	guides, err := api.service.ReadingGuides()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reading_guides": guides})
}

func (api httpAPI) adminReadingGuides(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var guide ReadingGuide
	if err := readJSON(r, &guide); err != nil {
		writeError(w, err)
		return
	}
	published, err := api.service.PublishReadingGuide(guide)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, published)
}

func (api httpAPI) readingRecommendations(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	recommendations, err := api.service.ReadingRecommendations(learnerID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, recommendations)
}

func (api httpAPI) readingAnnotations(w http.ResponseWriter, r *http.Request, learnerID, attemptID ID) {
	switch r.Method {
	case http.MethodGet:
		annotations, err := api.service.ReadingAnnotations(learnerID, attemptID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"annotations": annotations})
	case http.MethodPost:
		var request AddReadingAnnotationRequest
		if err := readJSON(r, &request); err != nil {
			writeError(w, err)
			return
		}
		annotation, err := api.service.AddReadingAnnotation(learnerID, attemptID, request)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, annotation)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
