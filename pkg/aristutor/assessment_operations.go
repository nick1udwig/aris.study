package aristutor

type AssessmentOperationsSummary struct {
	Total           int     `json:"total"`
	Queued          int     `json:"queued"`
	Running         int     `json:"running"`
	Completed       int     `json:"completed"`
	Failed          int     `json:"failed"`
	NeedsReview     int     `json:"needs_review"`
	Terminal        int     `json:"terminal"`
	FailureRate     float64 `json:"failure_rate"`
	NeedsReviewRate float64 `json:"needs_review_rate"`
}

func (s Store) AssessmentOperationsSummary() (AssessmentOperationsSummary, error) {
	db, err := s.database()
	if err != nil {
		return AssessmentOperationsSummary{}, err
	}
	var summary AssessmentOperationsSummary
	err = db.QueryRow(`SELECT COUNT(*),
		COALESCE(SUM(CASE WHEN status = 'queued' THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN status = 'running' THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN status = 'needs_review' THEN 1 ELSE 0 END), 0)
		FROM assessment_jobs`).Scan(&summary.Total, &summary.Queued, &summary.Running,
		&summary.Completed, &summary.Failed, &summary.NeedsReview)
	if err != nil {
		return AssessmentOperationsSummary{}, err
	}
	summary.Terminal = summary.Completed + summary.Failed + summary.NeedsReview
	if summary.Terminal > 0 {
		summary.FailureRate = float64(summary.Failed) / float64(summary.Terminal)
		summary.NeedsReviewRate = float64(summary.NeedsReview) / float64(summary.Terminal)
	}
	return summary, nil
}
