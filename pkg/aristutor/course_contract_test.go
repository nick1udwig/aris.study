package aristutor

import (
	"strings"
	"testing"
)

func TestCourseContractRequiresAuthoredCapabilities(t *testing.T) {
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	course.Capabilities = course.Capabilities[1:]
	if err := ValidateCourseContract(course); err == nil || !strings.Contains(err.Error(), "want exactly") {
		t.Fatalf("ValidateCourseContract() missing-capability error = %v", err)
	}
}

func TestCourseContractRequiresAuthoredLessonForEveryNode(t *testing.T) {
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	course.Activities = course.Activities[1:]
	if err := ValidateCourseContract(course); err == nil || !strings.Contains(err.Error(), "requires exactly one explicit lesson activity") {
		t.Fatalf("ValidateCourseContract() missing-activity error = %v", err)
	}
}

func TestCourseContractRejectsReleaseMismatch(t *testing.T) {
	course := finalizeTestCourse(MathAcademyWayCourse(), "tmaw@test")
	course.Capabilities[0].Ref.ReleaseID = "tmaw@other"
	if err := ValidateCourseContract(course); err == nil || !strings.Contains(err.Error(), "must be qualified") {
		t.Fatalf("ValidateCourseContract() release-mismatch error = %v", err)
	}
}
