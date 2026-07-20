package aristutor

import (
	"fmt"
	"math"
	"strings"
)

func (s Store) ProblemAttemptCount(learnerID, courseID, queueID, nodeID, knowledgePointID, problemID ID) (int, error) {
	db, err := s.database()
	if err != nil {
		return 0, err
	}
	query := `
		SELECT COUNT(*)
		FROM problem_attempts
		WHERE learner_id = ? AND course_id = ? AND node_id = ?
			AND knowledge_point_id = ? AND problem_id = ?`
	arguments := []any{learnerID, courseID, nodeID, knowledgePointID, problemID}
	if queueID != "" {
		query += " AND queue_id = ?"
		arguments = append(arguments, queueID)
	}
	var count int
	err = db.QueryRow(query, arguments...).Scan(&count)
	return count, err
}

func (s Store) EvidenceObservations(filter EvidenceFilter) ([]EvidenceObservation, error) {
	db, err := s.database()
	if err != nil {
		return nil, err
	}
	query := `
		SELECT id, event_id, learner_id, course_id, release_id, capability_id,
			rollup_course_id, rollup_node_id, criterion, outcome, score,
			criterion_feedback, activity_id, activity_version, content_version,
			independent, assistance_cost, retrieval_delay_hours, novelty, fresh,
			latency_ms, assessor, assessor_confidence, coverage_weight, ambiguous, abstained,
			policy_version, context, required_criteria_json, evidence_policy_json, eligible, observed_at
		FROM capability_observations
		WHERE 1 = 1`
	arguments := []any{}
	add := func(clause string, value any) {
		query += " AND " + clause
		arguments = append(arguments, value)
	}
	if filter.LearnerID != "" {
		add("learner_id = ?", filter.LearnerID)
	}
	if filter.CourseID != "" {
		add("course_id = ?", filter.CourseID)
	}
	if filter.ReleaseID != "" {
		add("release_id = ?", filter.ReleaseID)
	}
	if filter.CapabilityID != "" {
		add("capability_id = ?", filter.CapabilityID)
	}
	if filter.ActivityID != "" {
		add("activity_id = ?", filter.ActivityID)
	}
	if filter.Independent != nil {
		add("independent = ?", boolInt(*filter.Independent))
	}
	if filter.Eligible != nil {
		add("eligible = ?", boolInt(*filter.Eligible))
	}
	query += " ORDER BY observed_at DESC, id DESC"
	if filter.Limit > 0 {
		query += " LIMIT ?"
		arguments = append(arguments, filter.Limit)
	}
	rows, err := db.Query(query, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var observations []EvidenceObservation
	for rows.Next() {
		var observation EvidenceObservation
		var independent, fresh, ambiguous, abstained, eligible int
		var observedAt, criteriaJSON, policyJSON string
		if err := rows.Scan(
			&observation.ID, &observation.EventID, &observation.LearnerID,
			&observation.Capability.CourseID, &observation.Capability.ReleaseID,
			&observation.Capability.CapabilityID, &observation.RollupNode.CourseID,
			&observation.RollupNode.NodeID, &observation.Criterion, &observation.Outcome,
			&observation.Score, &observation.CriterionFeedback, &observation.ActivityID,
			&observation.ActivityVersion, &observation.ContentVersion, &independent,
			&observation.AssistanceCost, &observation.RetrievalDelayHours,
			&observation.Novelty, &fresh, &observation.LatencyMS, &observation.Assessor,
			&observation.AssessorConfidence, &observation.CoverageWeight, &ambiguous, &abstained,
			&observation.PolicyVersion, &observation.Context, &criteriaJSON, &policyJSON, &eligible, &observedAt,
		); err != nil {
			return nil, err
		}
		observation.Independent = independent != 0
		observation.Fresh = fresh != 0
		observation.Ambiguous = ambiguous != 0
		observation.Abstained = abstained != 0
		observation.Eligible = eligible != 0
		if err := unmarshalJSONColumn(criteriaJSON, &observation.RequiredCriteria); err != nil {
			return nil, err
		}
		if err := unmarshalJSONColumn(policyJSON, &observation.EvidencePolicy); err != nil {
			return nil, err
		}
		observation.ObservedAt, err = parseSQLTime(observedAt)
		if err != nil {
			return nil, err
		}
		observations = append(observations, observation)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return observations, nil
}

func validateCapabilityRef(reference CapabilityRef) error {
	if reference.CourseID == "" || reference.ReleaseID == "" || reference.CapabilityID == "" {
		return fmt.Errorf("capability reference requires course_id, release_id, and capability_id")
	}
	if strings.Contains(reference.QualifiedID(), "\x00") {
		return fmt.Errorf("capability reference contains a null byte")
	}
	return nil
}

func validateEvidenceObservation(observation EvidenceObservationPayload) error {
	if err := validateCapabilityRef(observation.Capability); err != nil {
		return err
	}
	if observation.RollupNode.CourseID == "" || observation.RollupNode.NodeID == "" {
		return fmt.Errorf("evidence observation requires a qualified rollup node")
	}
	if strings.TrimSpace(observation.Criterion) == "" {
		return fmt.Errorf("evidence observation requires a criterion")
	}
	if observation.ActivityID == "" || strings.TrimSpace(observation.ActivityVersion) == "" ||
		strings.TrimSpace(observation.ContentVersion) == "" {
		return fmt.Errorf("evidence observation requires activity and content versions")
	}
	if strings.TrimSpace(observation.Assessor) == "" || strings.TrimSpace(observation.PolicyVersion) == "" {
		return fmt.Errorf("evidence observation requires assessor and policy versions")
	}
	if math.IsNaN(observation.Score) || math.IsInf(observation.Score, 0) || observation.Score < 0 || observation.Score > 1 {
		return fmt.Errorf("evidence score must be between 0 and 1")
	}
	if math.IsNaN(observation.AssessorConfidence) || math.IsInf(observation.AssessorConfidence, 0) ||
		observation.AssessorConfidence < 0 || observation.AssessorConfidence > 1 {
		return fmt.Errorf("assessor confidence must be between 0 and 1")
	}
	coverage := normalizedCoverageWeight(observation.CoverageWeight)
	if math.IsNaN(coverage) || math.IsInf(coverage, 0) || coverage <= 0 || coverage > 1 {
		return fmt.Errorf("evidence coverage weight must be in (0, 1]")
	}
	if observation.AssistanceCost < 0 || observation.RetrievalDelayHours < 0 || observation.LatencyMS < 0 {
		return fmt.Errorf("evidence cost, delay, and latency cannot be negative")
	}
	if observation.Independent && observation.AssistanceCost != 0 {
		return fmt.Errorf("independent evidence cannot carry an assistance cost")
	}
	switch observation.Outcome {
	case EvidenceSatisfactory, EvidenceUnsatisfactory, EvidenceAmbiguous, EvidenceAbstained:
	default:
		return fmt.Errorf("unknown evidence outcome %q", observation.Outcome)
	}
	switch observation.Novelty {
	case NoveltyAcquisition, NoveltyRetrieval, NoveltyTransfer:
	default:
		return fmt.Errorf("unknown evidence novelty %q", observation.Novelty)
	}
	switch observation.Context {
	case EvidenceContextScaffolded, EvidenceContextUnprimed, EvidenceContextAuthentic:
	default:
		return fmt.Errorf("unknown evidence context %q", observation.Context)
	}
	return nil
}

func normalizedCoverageWeight(weight float64) float64 {
	if weight == 0 {
		return 1
	}
	return weight
}
