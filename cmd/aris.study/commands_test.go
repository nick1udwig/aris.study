package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestDispatchCommandPassesOnlyCommandArguments(t *testing.T) {
	var got []string
	registry := map[string]commandHandler{
		"test": func(args []string) error {
			got = append([]string(nil), args...)
			return nil
		},
	}
	if err := dispatchCommand(registry, []string{"test", "one", "two"}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"one", "two"}) {
		t.Fatalf("command arguments = %v", got)
	}
}

func TestCommandRegistryPreservesAliasesAndArgumentValidation(t *testing.T) {
	for _, name := range []string{
		"learner-trajectory", "trajectory", "profile", "status", "diagnostic",
		"start-diagnostic", "debug-skip", "debug-skip-problem", "report",
		"report-page", "debug-review", "start-debug-review",
	} {
		if commandRegistry[name] == nil {
			t.Errorf("command alias %q is not registered", name)
		}
	}
	for _, test := range []struct {
		name string
		args []string
		want string
	}{
		{name: "course", args: []string{"course"}, want: "course <course-id>"},
		{name: "status", args: []string{"status"}, want: "status <learner-id>"},
		{name: "frontier", args: []string{"frontier", "learner"}, want: "frontier <learner-id> <course-id>"},
		{name: "recent", args: []string{"recent", "learner"}, want: "recent <learner-id> <course-id>"},
	} {
		err := dispatchCommand(commandRegistry, test.args)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s argument error = %v, want %q", test.name, err, test.want)
		}
	}
}

func TestDispatchCommandRejectsUnknownCommand(t *testing.T) {
	err := dispatchCommand(map[string]commandHandler{}, []string{"missing"})
	if err == nil || !strings.Contains(err.Error(), `unknown command "missing"`) {
		t.Fatalf("unknown command error = %v", err)
	}
}
