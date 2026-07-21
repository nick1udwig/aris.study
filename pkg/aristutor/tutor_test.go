package aristutor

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
}
