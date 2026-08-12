package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"aris.study/pkg/arisstudy"
)

func migratePostgres(args []string) error {
	fs := flag.NewFlagSet("migrate-postgres", flag.ContinueOnError)
	sourceData := fs.String("source-data", ".aris.study", "SQLite data directory to import")
	coursesRoot := fs.String("courses", arisstudy.DefaultCourseRoot, "course graph directory used to migrate legacy events")
	timeout := fs.Duration("timeout", 30*time.Minute, "maximum migration duration")
	if err := fs.Parse(args); err != nil {
		return err
	}
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required for migrate-postgres")
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	report, err := arisstudy.MigrateSQLiteToPostgres(ctx, *sourceData, *coursesRoot, databaseURL)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		return err
	}
	fmt.Printf("PostgreSQL migration committed: %s\n", encoded)
	return nil
}
