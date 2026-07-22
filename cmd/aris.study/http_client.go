package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"aris.study/pkg/arisstudy"
)

func getJSON(args []string, path string) error {
	fs := flag.NewFlagSet("get", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return requestJSON(http.MethodGet, *api, path, nil)
}

func postJSON(args []string, path string, body []byte) error {
	fs := flag.NewFlagSet("post", flag.ExitOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, path, body)
}

func createLearner(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: aris.study create-learner <username> <password-or-sha256> [--raw-password] [--api URL]")
	}
	fs := flag.NewFlagSet("create-learner", flag.ContinueOnError)
	api := fs.String("api", defaultAPI, "backend API base URL")
	rawPassword := fs.Bool("raw-password", false, "SHA-256 hash the password before sending it")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("usage: aris.study create-learner <username> <password-or-sha256> [--raw-password] [--api URL]")
	}
	passwordHash := args[1]
	if *rawPassword {
		digest := sha256.Sum256([]byte(passwordHash))
		passwordHash = hex.EncodeToString(digest[:])
	}
	payload, err := json.Marshal(map[string]string{
		"username": args[0], "password_hash": passwordHash,
	})
	if err != nil {
		return err
	}
	return requestJSON(http.MethodPost, *api, "/admin/learners", payload)
}

func requestJSON(method, api, path string, body []byte) error {
	data, err := requestBytes(method, api, path, body)
	if err != nil {
		return err
	}
	return printJSON(data)
}

type httpResponseError struct {
	Status     string
	StatusCode int
	Code       string
	Message    string
}

func (e *httpResponseError) Error() string {
	return fmt.Sprintf("%s: %s", e.Status, e.Message)
}

func requestBytes(method, api, path string, body []byte) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, api+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token := strings.TrimSpace(os.Getenv("ARIS_STUDY_TOKEN")); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if method != http.MethodGet && method != http.MethodHead {
		keyBytes := make([]byte, 16)
		if _, err := rand.Read(keyBytes); err != nil {
			return nil, fmt.Errorf("generate idempotency key: %w", err)
		}
		req.Header.Set("Idempotency-Key", hex.EncodeToString(keyBytes))
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		payload := struct {
			Code  string `json:"code"`
			Error string `json:"error"`
		}{}
		message := string(bytes.TrimSpace(data))
		if json.Unmarshal(data, &payload) == nil && strings.TrimSpace(payload.Error) != "" {
			message = payload.Error
		}
		return nil, &httpResponseError{
			Status: resp.Status, StatusCode: resp.StatusCode,
			Code: strings.TrimSpace(payload.Code), Message: message,
		}
	}
	return data, nil
}

func printJSON(data []byte) error {
	var pretty bytes.Buffer
	if json.Valid(data) {
		if err := json.Indent(&pretty, data, "", "  "); err == nil {
			fmt.Println(pretty.String())
			return nil
		}
	}
	fmt.Print(string(data))
	return nil
}

func printQueue(data []byte) error {
	var queue arisstudy.LessonQueue
	if err := json.Unmarshal(data, &queue); err != nil {
		return err
	}
	fmt.Printf("queue: %s course=%s session=%s seed=%d planner=%s\n", queue.ID, queue.CourseID, queue.SessionID, queue.Seed, queue.AgentTrace.Provider)
	for i, item := range queue.Items {
		fmt.Printf("%d. %s %s", i+1, item.Type, item.NodeID)
		if len(item.ReviewOf) > 0 {
			fmt.Printf(" review_of=%s", joinCapabilityRefs(item.ReviewOf))
		}
		if item.Reason != "" {
			fmt.Printf(" - %s", item.Reason)
		}
		fmt.Println()
	}
	return nil
}
