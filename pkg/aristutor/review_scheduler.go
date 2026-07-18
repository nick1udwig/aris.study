package aristutor

import (
	"math"
	"time"
)

// This is deliberately an explainable approximation rather than a claim to
// reproduce Math Academy's proprietary FIRe scheduler. It preserves the
// important learning-science behavior: retrieval is delayed, successful
// intervals expand, failures contract them, and early implicit practice earns
// discounted credit through encompassing edges.
const (
	defaultReviewEase          = 2.2
	minimumReviewEase          = 1.3
	maximumReviewEase          = 3.2
	initialReviewIntervalHours = 24.0
	reviewRetryDelay           = 45 * time.Minute
	maximumReviewIntervalHours = 5 * 365 * 24
)

func reviewScore(correct, total int) float64 {
	if total <= 0 {
		return 1
	}
	return clampFloat(float64(correct)/float64(total), 0, 1)
}

func reviewPerformanceScore(correct, total, attempts int) float64 {
	if attempts <= 0 {
		return reviewScore(correct, total)
	}
	return clampFloat(float64(correct)/float64(attempts), 0, 1)
}

func scheduleInitialReview(profile *LearnerProfile, nodeID ID, at time.Time, score float64) {
	review := profile.Reviews[nodeID]
	review.NodeID = nodeID
	review.SuccessfulReps++
	if review.EffectiveReps < float64(review.SuccessfulReps) {
		review.EffectiveReps = float64(review.SuccessfulReps)
	}
	review.LastScore = score
	review.LastLookedUp = false
	review.LastReviewedAt = at
	review.LastScheduledAt = at
	if review.EaseFactor == 0 {
		// Strong initial performance permits a modestly longer first delay;
		// barely-passing performance gets an earlier retrieval opportunity.
		review.EaseFactor = clampFloat(1.8+0.6*score, minimumReviewEase, maximumReviewEase)
	}
	performanceFactor := 0.5 + 0.5*score
	review.IntervalHours = initialReviewIntervalHours * performanceFactor
	review.DueAt = addHours(at, review.IntervalHours)
	profile.Reviews[nodeID] = review
}

func scheduleExplicitReview(profile *LearnerProfile, nodeID ID, at time.Time, score float64, lookedUp, success bool) {
	review := profile.Reviews[nodeID]
	review.NodeID = nodeID
	if review.EaseFactor == 0 {
		review.EaseFactor = defaultReviewEase
	}
	previousReviewAt := review.LastReviewedAt
	review.LastScore = score
	review.LastLookedUp = lookedUp
	review.LastReviewedAt = at
	review.LastScheduledAt = at
	if !success {
		review.Lapses++
		if review.SuccessfulReps > 0 {
			review.SuccessfulReps--
		}
		review.EffectiveReps = math.Max(0, review.EffectiveReps-0.5)
		review.EaseFactor = clampFloat(review.EaseFactor-0.2, minimumReviewEase, maximumReviewEase)
		if review.IntervalHours <= 0 {
			review.IntervalHours = initialReviewIntervalHours
		}
		review.IntervalHours = math.Max(6, review.IntervalHours*0.35)
		review.DueAt = at.Add(reviewRetryDelay)
		profile.Reviews[nodeID] = review
		return
	}

	// A successful retry shortly after a lapse restores the memory, but is not
	// counted as a fully spaced repetition because recall was not yet effortful.
	isRecoveryRetry := review.Lapses > 0 && !previousReviewAt.IsZero() && at.Sub(previousReviewAt) < 6*time.Hour
	quality := clampFloat((score-0.8)/0.2, 0, 1)
	review.EaseFactor = clampFloat(review.EaseFactor+0.05+0.1*quality, minimumReviewEase, maximumReviewEase)
	if review.IntervalHours <= 0 {
		review.IntervalHours = initialReviewIntervalHours
	}
	if isRecoveryRetry {
		review.IntervalHours = math.Max(12, review.IntervalHours)
		review.LastLookedUp = false
		review.DueAt = addHours(at, review.IntervalHours)
		profile.Reviews[nodeID] = review
		return
	}

	review.SuccessfulReps++
	review.EffectiveReps = math.Max(review.EffectiveReps+1, float64(review.SuccessfulReps))
	growth := 1.8 + 0.6*quality
	review.IntervalHours = clampFloat(review.IntervalHours*growth, 12, maximumReviewIntervalHours)
	review.DueAt = addHours(at, review.IntervalHours)
	profile.Reviews[nodeID] = review
}

func applyImplicitReviewCredit(review *ReviewRecord, nodeID ID, at time.Time, weight float64) {
	if weight <= 0 {
		return
	}
	review.NodeID = nodeID
	if review.EaseFactor == 0 {
		review.EaseFactor = defaultReviewEase
	}
	if review.IntervalHours <= 0 {
		review.IntervalHours = initialReviewIntervalHours
	}
	previousInterval := review.IntervalHours
	previousDueAt := review.DueAt
	elapsedHours := review.IntervalHours
	if !review.LastReviewedAt.IsZero() {
		elapsedHours = math.Max(0, at.Sub(review.LastReviewedAt).Hours())
	}
	// Early practice is not wasted, but receives only fractional credit. Once
	// the scheduled interval has elapsed, the credit is no longer discounted.
	readiness := clampFloat(elapsedHours/review.IntervalHours, 0.05, 1)
	credit := clampFloat(weight, 0, 1) * readiness
	review.ImplicitReps += credit
	review.EffectiveReps += credit
	fullReview := reviewCoverageComplete(weight) && readiness >= 0.8
	if fullReview {
		review.SuccessfulReps++
	}
	review.IntervalHours = clampFloat(
		review.IntervalHours*math.Pow(review.EaseFactor, credit),
		6,
		maximumReviewIntervalHours,
	)
	review.LastScheduledAt = at
	if fullReview {
		review.LastReviewedAt = at
		review.DueAt = addHours(at, review.IntervalHours)
		return
	}
	// Fractional encompassing practice earns proportional interval credit, but
	// it does not restart a full interval from the incidental-practice time.
	// Keep the original review anchor and extend only by the interval gained.
	if previousDueAt.IsZero() {
		if review.LastReviewedAt.IsZero() {
			previousDueAt = at
		} else {
			previousDueAt = addHours(review.LastReviewedAt, previousInterval)
		}
	}
	review.DueAt = addHours(previousDueAt, review.IntervalHours-previousInterval)
}

func addHours(at time.Time, hours float64) time.Time {
	return at.Add(time.Duration(hours * float64(time.Hour)))
}

func clampFloat(value, minimum, maximum float64) float64 {
	return math.Min(maximum, math.Max(minimum, value))
}
