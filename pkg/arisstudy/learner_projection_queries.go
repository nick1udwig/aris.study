package arisstudy

import "time"

// learnerProjectionRepository exposes bounded reads backed by transactional
// projections. Repository implementations that do not provide these methods
// retain the event-log fallbacks in the service layer.
type learnerProjectionRepository interface {
	StudyMillisecondsSince(learnerID ID, since time.Time) (int64, error)
	EventsForLearnerSession(learnerID, sessionID ID) ([]Event, error)
	LearnerCourseActivities(learnerID ID) (map[ID]learnerCourseActivity, error)
	LearnerEventsPage(learnerID ID, query learnerEventQuery) (learnerEventPage, error)
}

type learnerCourseActivity struct {
	CourseID             ID
	FirstStudiedAt       time.Time
	LastStudiedAt        time.Time
	LastActionAt         time.Time
	EventCount           int
	Sessions             int
	ProblemAttempts      int
	SatisfactoryProblems int
	LessonCompletions    int
	LessonFailures       int
	ReviewCompletions    int
	ReviewCorrect        int
	ReviewTotal          int
}

type learnerEventQuery struct {
	CourseID   ID
	EventTypes []EventType
	Offset     int
	Limit      int
}

type learnerEventPage struct {
	Events []Event
	Total  int
}

func learnerProjectionFor(repository Repository) (learnerProjectionRepository, bool) {
	if projected, ok := repository.(learnerProjectionRepository); ok {
		return projected, true
	}
	switch typed := repository.(type) {
	case RepositorySet:
		projected, ok := typed.LearnerRepository.(learnerProjectionRepository)
		return projected, ok
	case *RepositorySet:
		projected, ok := typed.LearnerRepository.(learnerProjectionRepository)
		return projected, ok
	default:
		return nil, false
	}
}
