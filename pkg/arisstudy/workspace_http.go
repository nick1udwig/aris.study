package arisstudy

import (
	"errors"
	"net/http"
	"strings"
	"time"
)

func (api httpAPI) works(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	works, err := api.service.AvailableWorks()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"works": works})
}

func (api httpAPI) work(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/works/"))
	if len(parts) == 0 {
		writeError(w, errors.New("work id is required"))
		return
	}
	work, err := api.service.Store.Work(ID(parts[0]))
	if err != nil {
		writeError(w, err)
		return
	}
	if len(parts) == 1 {
		editions, err := api.service.Store.Editions(work.ID)
		if err != nil {
			writeError(w, err)
			return
		}
		available := editions[:0]
		for _, edition := range editions {
			if edition.Rights != RightsRestricted {
				available = append(available, edition)
			}
		}
		writeJSON(w, http.StatusOK, WorkCatalogEntry{Work: work, Editions: available})
		return
	}
	if len(parts) == 4 && parts[1] == "editions" && parts[3] == "segments" {
		edition, err := api.service.Store.Edition(ID(parts[2]))
		if err != nil {
			writeError(w, err)
			return
		}
		if edition.WorkID != work.ID || edition.Rights == RightsRestricted {
			writeError(w, errors.New("edition is not available for this work"))
			return
		}
		segments, err := api.service.Store.Segments(edition.ID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"edition": edition, "segments": segments})
		return
	}
	http.NotFound(w, r)
}

func (api httpAPI) sourcePacket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	parts := splitPath(strings.TrimPrefix(r.URL.Path, "/source-packets/"))
	if len(parts) != 1 {
		http.NotFound(w, r)
		return
	}
	packet, err := api.service.LearnerSourcePacket(ID(parts[0]))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, packet)
}

func (api httpAPI) activities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	definitions, err := api.service.ActivityDefinitions()
	if err != nil {
		writeError(w, err)
		return
	}
	for index := range definitions {
		definitions[index] = learnerFacingActivity(definitions[index])
	}
	writeJSON(w, http.StatusOK, map[string]any{"activities": definitions})
}

func (api httpAPI) adminWorks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		works, err := api.service.Store.Works()
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"works": works})
	case http.MethodPost:
		var publication WorkPublication
		if err := readJSON(r, &publication); err != nil {
			writeError(w, err)
			return
		}
		published, err := api.service.PublishWork(publication)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, published)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api httpAPI) adminSourcePackets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var packet SourcePacket
	if err := readJSON(r, &packet); err != nil {
		writeError(w, err)
		return
	}
	published, err := api.service.PublishSourcePacket(packet)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, published)
}

func (api httpAPI) adminActivities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var definition ActivityDefinition
	if err := readJSON(r, &definition); err != nil {
		writeError(w, err)
		return
	}
	published, err := api.service.PublishActivityDefinition(definition)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, published)
}

func (api httpAPI) activityAttempts(w http.ResponseWriter, r *http.Request, learnerID ID) {
	switch r.Method {
	case http.MethodGet:
		attempts, err := api.service.ActivityAttempts(learnerID)
		if err != nil {
			writeError(w, err)
			return
		}
		for index := range attempts {
			attempts[index] = learnerFacingAttempt(attempts[index])
		}
		writeJSON(w, http.StatusOK, map[string]any{"attempts": attempts})
	case http.MethodPost:
		var request StartActivityAttemptRequest
		if err := readJSON(r, &request); err != nil {
			writeError(w, err)
			return
		}
		attempt, err := api.service.StartActivityAttempt(learnerID, request)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, learnerFacingAttempt(attempt))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api httpAPI) activityAttempt(w http.ResponseWriter, r *http.Request, learnerID, attemptID ID, rest []string) {
	if len(rest) == 0 && r.Method == http.MethodGet {
		attempt, submissions, err := api.service.ActivityAttempt(learnerID, attemptID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"attempt": learnerFacingAttempt(attempt), "submissions": submissions})
		return
	}
	if len(rest) == 1 && rest[0] == "source-packet" && r.Method == http.MethodGet {
		access, err := api.service.ActivitySourcePacket(learnerID, attemptID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, access)
		return
	}
	if len(rest) == 1 && rest[0] == "annotations" {
		api.readingAnnotations(w, r, learnerID, attemptID)
		return
	}
	if len(rest) == 1 && rest[0] == "ask" && r.Method == http.MethodPost {
		var question TutorQuestion
		if err := readJSON(r, &question); err != nil {
			writeError(w, err)
			return
		}
		answer, err := api.service.AskReadingTutor(r.Context(), learnerID, attemptID, question)
		if err != nil {
			writeError(w, err)
			return
		}
		answer.AgentTrace = AgentTrace{}
		writeJSON(w, http.StatusOK, answer)
		return
	}
	if len(rest) == 1 && rest[0] == "stages" && r.Method == http.MethodPost {
		var request SubmitActivityStageRequest
		if err := readJSON(r, &request); err != nil {
			writeError(w, err)
			return
		}
		attempt, err := api.service.SubmitActivityStage(learnerID, attemptID, request)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, learnerFacingAttempt(attempt))
		return
	}
	if len(rest) == 1 && rest[0] == "complete" && r.Method == http.MethodPost {
		attempt, err := api.service.CompleteActivityAttempt(learnerID, attemptID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, learnerFacingAttempt(attempt))
		return
	}
	w.WriteHeader(http.StatusMethodNotAllowed)
}

func (api httpAPI) artifacts(w http.ResponseWriter, r *http.Request, learnerID ID) {
	switch r.Method {
	case http.MethodGet:
		artifacts, err := api.service.Artifacts(learnerID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"artifacts": artifacts})
	case http.MethodPost:
		var request CreateArtifactRequest
		if err := readJSON(r, &request); err != nil {
			writeError(w, err)
			return
		}
		artifact, err := api.service.CreateArtifact(learnerID, request)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, artifact)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api httpAPI) artifact(w http.ResponseWriter, r *http.Request, learnerID, artifactID ID, rest []string) {
	if len(rest) == 0 && r.Method == http.MethodGet {
		artifact, err := api.service.Artifact(learnerID, artifactID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, artifact)
		return
	}
	if len(rest) == 1 && rest[0] == "revisions" && r.Method == http.MethodPost {
		var request ReviseArtifactRequest
		if err := readJSON(r, &request); err != nil {
			writeError(w, err)
			return
		}
		artifact, err := api.service.ReviseArtifact(learnerID, artifactID, request)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, artifact)
		return
	}
	w.WriteHeader(http.StatusMethodNotAllowed)
}

func (api httpAPI) dialogues(w http.ResponseWriter, r *http.Request, learnerID ID) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var request StartDialogueRequest
	if err := readJSON(r, &request); err != nil {
		writeError(w, err)
		return
	}
	dialogue, err := api.service.StartDialogue(learnerID, request)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dialogue)
}

func (api httpAPI) dialogue(w http.ResponseWriter, r *http.Request, learnerID, dialogueID ID, rest []string) {
	if len(rest) == 0 && r.Method == http.MethodGet {
		dialogue, err := api.service.Dialogue(learnerID, dialogueID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, dialogue)
		return
	}
	if len(rest) == 1 && rest[0] == "turns" && r.Method == http.MethodPost {
		var request AddDialogueTurnRequest
		if err := readJSON(r, &request); err != nil {
			writeError(w, err)
			return
		}
		if principal, ok := PrincipalFromContext(r.Context()); ok && principal.Role == RoleLearner && request.Role != DialogueLearner {
			writeAuthError(w, http.StatusForbidden, errors.New("learners may only add learner dialogue turns"))
			return
		}
		dialogue, err := api.service.AddDialogueTurn(learnerID, dialogueID, request)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, dialogue)
		return
	}
	w.WriteHeader(http.StatusMethodNotAllowed)
}

func (api httpAPI) assessments(w http.ResponseWriter, r *http.Request, learnerID ID) {
	switch r.Method {
	case http.MethodGet:
		jobs, err := api.service.AssessmentJobs(learnerID)
		if err != nil {
			writeError(w, err)
			return
		}
		for index := range jobs {
			jobs[index] = api.learnerFacingAssessment(jobs[index])
		}
		writeJSON(w, http.StatusOK, map[string]any{"assessments": jobs})
	case http.MethodPost:
		var request QueueAssessmentRequest
		if err := readJSON(r, &request); err != nil {
			writeError(w, err)
			return
		}
		job, err := api.service.QueueAssessment(learnerID, request)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, api.learnerFacingAssessment(job))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (api httpAPI) assessment(w http.ResponseWriter, r *http.Request, learnerID, jobID ID, rest []string) {
	if len(rest) != 0 || r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	job, err := api.service.AssessmentJob(learnerID, jobID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, api.learnerFacingAssessment(job))
}

func learnerFacingActivity(definition ActivityDefinition) ActivityDefinition {
	if !definition.Support.RevealRubric {
		definition.Rubric = nil
	}
	return definition
}

func learnerFacingAttempt(attempt ActivityAttempt) ActivityAttempt {
	attempt.Definition = learnerFacingActivity(attempt.Definition)
	return attempt
}

func (api httpAPI) learnerFacingAssessment(job AssessmentJob) AssessmentJob {
	job.Rubric = StructuredRubric{}
	// Worker identities and lease deadlines are queue-control details, not part
	// of the learner contract. Keeping them out of responses also prevents a
	// client from treating a transient claim as durable assessment state.
	job.WorkerID = ""
	job.LeaseExpiresAt = time.Time{}
	attempt, err := api.service.Store.ActivityAttempt(job.AttemptID)
	if err == nil && attempt.Definition.Kind == ActivityStudio && job.Kind == "blind" {
		submissions, submissionErr := api.service.Store.StageSubmissions(attempt.ID)
		transferSubmitted := false
		if submissionErr == nil {
			for _, submission := range submissions {
				if submission.StageID == "transfer" {
					transferSubmitted = true
					break
				}
			}
		}
		if !transferSubmitted && job.Result != nil {
			job.Result = nil
			job.FeedbackWithheld = true
		}
	}
	if err == nil && attempt.Definition.Kind == ActivityReading && job.Kind == "reading_after" {
		guide, guideErr := api.service.Store.ReadingGuideByActivity(attempt.ActivityID, attempt.ActivityVersion)
		delayedSubmitted := false
		if guideErr == nil && len(guide.Steps) > 0 {
			submissions, submissionErr := api.service.Store.StageSubmissions(attempt.ID)
			if submissionErr == nil {
				delayedID := guide.Steps[len(guide.Steps)-1].ID
				for _, submission := range submissions {
					if submission.StageID == delayedID {
						delayedSubmitted = true
						break
					}
				}
			}
		}
		if !delayedSubmitted && job.Result != nil {
			job.Result = nil
			job.FeedbackWithheld = true
		}
	}
	return job
}
