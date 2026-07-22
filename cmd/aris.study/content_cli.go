package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func contentAnalytics(args []string) error {
	fs := flag.NewFlagSet("content-analytics", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	course := fs.String("course", "", "course id")
	node := fs.String("node", "", "node id")
	kp := fs.String("kp", "", "knowledge point id")
	problem := fs.String("problem", "", "problem id")
	version := fs.String("version", "", "content version fingerprint")
	minExposures := fs.Int("min-exposures", 0, "minimum learner exposures")
	limit := fs.Int("limit", 200, "maximum rows")
	if err := fs.Parse(args); err != nil {
		return err
	}
	values := url.Values{}
	setQueryValue(values, "course", *course)
	setQueryValue(values, "node", *node)
	setQueryValue(values, "knowledge_point", *kp)
	setQueryValue(values, "problem", *problem)
	setQueryValue(values, "content_version", *version)
	values.Set("min_exposures", fmt.Sprint(*minExposures))
	values.Set("limit", fmt.Sprint(*limit))
	return requestJSON(http.MethodGet, *api, "/analytics/content?"+values.Encode(), nil)
}

func contentSignals(args []string) error {
	fs := flag.NewFlagSet("content-signals", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	kind := fs.String("kind", "", "tutor_chat or reported_error")
	course := fs.String("course", "", "course id")
	status := fs.String("status", "", "report status")
	version := fs.String("version", "", "content version fingerprint")
	limit := fs.Int("limit", 100, "maximum rows")
	if err := fs.Parse(args); err != nil {
		return err
	}
	values := url.Values{}
	setQueryValue(values, "kind", *kind)
	setQueryValue(values, "course", *course)
	setQueryValue(values, "status", *status)
	setQueryValue(values, "content_version", *version)
	values.Set("limit", fmt.Sprint(*limit))
	return requestJSON(http.MethodGet, *api, "/analytics/signals?"+values.Encode(), nil)
}

func changeContentReport(args []string) error {
	if len(args) < 1 {
		return errors.New("usage: aris.study content-report <report-id> --status resolved --resolution text")
	}
	reportID := args[0]
	fs := flag.NewFlagSet("content-report", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	status := fs.String("status", "", "open, investigating, resolved, or dismissed")
	resolution := fs.String("resolution", "", "resolution note")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	body, err := json.Marshal(map[string]string{"status": *status, "resolution": *resolution})
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPatch, *api, "/content-reports/"+url.PathEscape(reportID), body)
}

func setQueryValue(values url.Values, name, value string) {
	if strings.TrimSpace(value) != "" {
		values.Set(name, value)
	}
}
