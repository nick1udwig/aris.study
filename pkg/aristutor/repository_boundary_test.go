package aristutor

import "testing"

var _ ContentRepository = Store{}
var _ LearnerRepository = Store{}
var _ Repository = RepositorySet{}

func TestRepositorySetCanSeparateImmutableContentFromLearnerData(t *testing.T) {
	store := newTestStore(t)
	repository := NewRepositorySet(store, store)
	service := NewService(repository, stubPlanner{})
	if _, err := service.CreateLearner("learner"); err != nil {
		t.Fatal(err)
	}
	courses, err := service.Courses()
	if err != nil || len(courses) == 0 {
		t.Fatalf("split repository course read = %+v, %v", courses, err)
	}
	profile, err := service.Learner("learner")
	if err != nil || profile.LearnerID != "learner" {
		t.Fatalf("split repository learner read = %+v, %v", profile, err)
	}
}
