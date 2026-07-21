package arisstudy

// reviewPerformanceScore is an activity-quality summary used for feedback and
// rewards. It never schedules review or changes capability status; individual
// evidence observations own those decisions.
func reviewPerformanceScore(correct, total, attempts int) float64 {
	if total <= 0 {
		return 1
	}
	accuracy := float64(correct) / float64(total)
	if attempts <= total || attempts <= 0 {
		return clamp01(accuracy)
	}
	efficiency := float64(total) / float64(attempts)
	return clamp01(accuracy * efficiency)
}
