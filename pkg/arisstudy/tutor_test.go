package arisstudy

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGeneralTutorOutputSchemaOmitsUnsupportedUniqueItems(t *testing.T) {
	schema := generalTutorOutputSchema(TutorRequest{
		Courses: []Course{{ID: "course-a"}, {ID: "course-b"}},
	})
	encoded, err := json.Marshal(schema)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), `"uniqueItems"`) {
		t.Fatalf("general tutor output schema contains unsupported uniqueItems: %s", encoded)
	}
	for _, required := range []string{`"goal_decision"`, `"intent"`, `"evidence"`, `"discuss"`, `"propose"`, `"save"`, `"revise"`, `"remove"`, `"status"`, `"clarify"`} {
		if !strings.Contains(string(encoded), required) {
			t.Fatalf("general tutor output schema omitted %s: %s", required, encoded)
		}
	}
	if strings.Contains(string(encoded), `"goal_action"`) {
		t.Fatalf("general tutor output schema retained old goal_action shape: %s", encoded)
	}
}
