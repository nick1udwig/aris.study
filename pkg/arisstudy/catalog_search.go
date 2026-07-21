package arisstudy

import (
	"errors"
	"sort"
	"strings"
)

const CatalogSearchPolicyVersion = "learning-catalog-search-v1"

type CatalogSearchResult struct {
	ID              string       `json:"id"`
	Kind            string       `json:"kind"`
	Title           string       `json:"title"`
	Subtitle        string       `json:"subtitle,omitempty"`
	Description     string       `json:"description,omitempty"`
	CourseID        ID           `json:"course_id,omitempty"`
	NodeID          ID           `json:"node_id,omitempty"`
	ActivityID      ID           `json:"activity_id,omitempty"`
	ActivityVersion string       `json:"activity_version,omitempty"`
	ActivityKind    ActivityKind `json:"activity_kind,omitempty"`
	AttemptID       ID           `json:"attempt_id,omitempty"`
	WorkID          ID           `json:"work_id,omitempty"`
	Readiness       string       `json:"readiness"`
	Why             string       `json:"why"`
	Action          string       `json:"action,omitempty"`
	Score           int          `json:"score"`
}

type CatalogSearchResponse struct {
	Query         string                `json:"query"`
	PolicyVersion string                `json:"policy_version"`
	Results       []CatalogSearchResult `json:"results"`
}

func (s Service) SearchLearningCatalog(learnerID ID, query string) (CatalogSearchResponse, error) {
	query = strings.TrimSpace(query)
	if len([]rune(query)) < 2 || len([]rune(query)) > 200 {
		return CatalogSearchResponse{}, errors.New("search query must contain 2 to 200 characters")
	}
	learner, err := s.Learner(learnerID)
	if err != nil {
		return CatalogSearchResponse{}, err
	}
	courses, err := s.Store.LoadCourses()
	if err != nil {
		return CatalogSearchResponse{}, err
	}
	var results []CatalogSearchResult
	for _, course := range courses {
		if score := catalogMatchScore(query, course.Title, course.Description+" "+course.Source); score > 0 {
			results = append(results, CatalogSearchResult{
				ID: "course:" + string(course.ID), Kind: "course", Title: course.Title,
				Subtitle: "Course", Description: course.Description, CourseID: course.ID,
				Readiness: "Open the course to inspect placement and prerequisite readiness.",
				Why:       "Matches the published course catalog.", Action: "course", Score: score,
			})
		}
		for _, node := range course.Nodes {
			keywords := node.Summary + " " + strings.Join(node.Tags, " ")
			for _, point := range node.KnowledgePoints {
				keywords += " " + point.Title
			}
			if score := catalogMatchScore(query, node.Title, keywords); score > 0 {
				readiness := "Today verifies prerequisites before this lesson can start."
				state := nodeLearningState(course, node.ID, learner)
				if len(state.Capabilities) == 0 && state.ActivityCompleted {
					readiness = "Orientation activity completed; it carries no capability claim."
				} else if state.ReadyToLayer {
					readiness = "Previously studied; retrieval may be scheduled when due."
				} else if state.ActivityCompleted {
					readiness = "Activity completed, but one or more capability targets still need evidence."
				}
				results = append(results, CatalogSearchResult{
					ID: "lesson:" + string(course.ID) + ":" + string(node.ID), Kind: "lesson",
					Title: node.Title, Subtitle: course.Title, Description: node.Summary,
					CourseID: course.ID, NodeID: node.ID, Readiness: readiness,
					Why: "Matches a lesson or capability in this course.", Action: "course", Score: score,
				})
			}
		}
	}

	attempts, err := s.Store.ActivityAttempts(learnerID)
	if err != nil {
		return CatalogSearchResponse{}, err
	}
	attemptByActivity := map[string]ActivityAttempt{}
	for _, attempt := range attempts {
		key := activityIdentity(attempt.ActivityID, attempt.ActivityVersion)
		if _, exists := attemptByActivity[key]; !exists || attempt.Status == AttemptActive {
			attemptByActivity[key] = attempt
		}
	}
	readingReadiness, err := s.searchReadingReadiness(learnerID)
	if err != nil {
		return CatalogSearchResponse{}, err
	}
	definitions, err := s.Store.ActivityDefinitions()
	if err != nil {
		return CatalogSearchResponse{}, err
	}
	latestDefinitions := map[ID]ActivityDefinition{}
	for _, definition := range definitions {
		prior, exists := latestDefinitions[definition.ID]
		if !exists || definition.CreatedAt.After(prior.CreatedAt) ||
			(definition.CreatedAt.Equal(prior.CreatedAt) && definition.Version > prior.Version) {
			latestDefinitions[definition.ID] = definition
		}
	}
	for _, definition := range latestDefinitions {
		if definition.Kind == ActivityLesson {
			continue
		}
		if score := catalogMatchScore(query, definition.Title, definition.Instructions+" "+string(definition.Kind)); score > 0 {
			key := activityIdentity(definition.ID, definition.Version)
			result := CatalogSearchResult{
				ID: "activity:" + key, Kind: "workspace", Title: definition.Title,
				Subtitle: strings.ReplaceAll(string(definition.Kind), "_", " "), Description: definition.Instructions,
				CourseID: definition.CourseID, NodeID: definition.NodeID,
				ActivityID: definition.ID, ActivityVersion: definition.Version, ActivityKind: definition.Kind,
				Readiness: "Available as a new bounded learning workspace.",
				Why:       "Matches a published activity with preserved artifacts and evidence boundaries.",
				Action:    "activity", Score: score,
			}
			attempt, hasAttempt := attemptByActivity[key]
			if hasAttempt {
				switch attempt.Status {
				case AttemptActive:
					result.AttemptID = attempt.ID
					result.Readiness = "In progress; resume at the preserved stage boundary."
					result.Why = "Matches an active workspace without losing its source or assistance context."
				case AttemptCompleted:
					result.Readiness = "Completed; the artifact and evidence remain available in Workspaces."
					result.Action = ""
				}
			}
			if definition.Kind == ActivityReading && (!hasAttempt || attempt.Status == AttemptAbandoned) {
				if readiness, exists := readingReadiness[key]; exists {
					result.Readiness = readiness
					if readiness != "ready now" && result.AttemptID == "" {
						result.Action = ""
					}
				} else if result.AttemptID == "" {
					result.Readiness = "Already completed or not currently recommended."
					result.Action = ""
				}
			}
			results = append(results, result)
		}
	}

	works, err := s.AvailableWorks()
	if err != nil {
		return CatalogSearchResponse{}, err
	}
	guides, err := s.Store.ReadingGuides()
	if err != nil {
		return CatalogSearchResponse{}, err
	}
	guideByWork := map[ID]ReadingGuide{}
	for _, guide := range guides {
		prior, exists := guideByWork[guide.WorkID]
		if !exists || guide.CreatedAt.After(prior.CreatedAt) {
			guideByWork[guide.WorkID] = guide
		}
	}
	for _, entry := range works {
		work := entry.Work
		if score := catalogMatchScore(query, work.Title, work.Creator+" "+work.Description+" "+strings.Join(work.Subjects, " ")); score > 0 {
			result := CatalogSearchResult{
				ID: "work:" + string(work.ID), Kind: "work", Title: work.Title,
				Subtitle: work.Creator, Description: work.Description, WorkID: work.ID,
				Readiness: "A rights-cleared edition is available; no guided cycle is published yet.",
				Why:       "Matches the rights-cleared Great Works corpus.", Score: score,
			}
			if guide, exists := guideByWork[work.ID]; exists {
				key := activityIdentity(guide.ActivityID, guide.ActivityVersion)
				result.ActivityID, result.ActivityVersion, result.ActivityKind = guide.ActivityID, guide.ActivityVersion, ActivityReading
				result.Readiness = readingReadiness[key]
				if result.Readiness == "" {
					result.Readiness = "Guided reading is published but not currently recommended."
				}
				if result.Readiness == "ready now" {
					result.Action = "activity"
				}
				if attempt := attemptByActivity[key]; attempt.Status == AttemptActive {
					result.AttemptID = attempt.ID
					result.Action = "activity"
					result.Readiness = "In progress; resume the preserved reading stage."
				}
			}
			results = append(results, result)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		if results[i].Title != results[j].Title {
			return results[i].Title < results[j].Title
		}
		if results[i].Kind != results[j].Kind {
			return results[i].Kind < results[j].Kind
		}
		return results[i].ID < results[j].ID
	})
	if len(results) > 20 {
		results = results[:20]
	}
	return CatalogSearchResponse{Query: query, PolicyVersion: CatalogSearchPolicyVersion, Results: results}, nil
}

func (s Service) searchReadingReadiness(learnerID ID) (map[string]string, error) {
	recommendations, err := s.ReadingRecommendations(learnerID)
	if err != nil {
		return nil, err
	}
	result := map[string]string{}
	if recommendations.Recommended != nil {
		result[activityIdentity(recommendations.Recommended.Guide.ActivityID, recommendations.Recommended.Guide.ActivityVersion)] = recommendations.Recommended.Readiness
	}
	for _, recommendation := range recommendations.Alternatives {
		result[activityIdentity(recommendation.Guide.ActivityID, recommendation.Guide.ActivityVersion)] = recommendation.Readiness
	}
	return result, nil
}

func catalogMatchScore(query, title, body string) int {
	query = strings.ToLower(strings.TrimSpace(query))
	title = strings.ToLower(title)
	body = strings.ToLower(body)
	if query == title {
		return 120
	}
	score := 0
	if strings.HasPrefix(title, query) {
		score += 80
	} else if strings.Contains(title, query) {
		score += 55
	}
	for _, token := range strings.Fields(query) {
		if strings.Contains(title, token) {
			score += 14
		} else if strings.Contains(body, token) {
			score += 5
		} else {
			return 0
		}
	}
	return score
}
