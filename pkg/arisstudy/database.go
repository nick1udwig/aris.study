package arisstudy

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type databaseDialect uint8

const (
	dialectSQLite databaseDialect = iota
	dialectPostgres
)

type storeState struct {
	once        sync.Once
	db          *storeDB
	err         error
	dialect     databaseDialect
	databaseURL string
}

// storeDB keeps the repository SQL shared between the legacy SQLite fixture
// and PostgreSQL. PostgreSQL uses numbered parameters; repository queries use
// question-mark parameters so the same contract can still run against both
// engines during migration verification.
type storeDB struct {
	raw     *sql.DB
	dialect databaseDialect
}

func (db *storeDB) Exec(query string, args ...any) (sql.Result, error) {
	return db.raw.Exec(rebindSQL(db.dialect, query), args...)
}

func (db *storeDB) Query(query string, args ...any) (*sql.Rows, error) {
	return db.raw.Query(rebindSQL(db.dialect, query), args...)
}

func (db *storeDB) QueryRow(query string, args ...any) *sql.Row {
	return db.raw.QueryRow(rebindSQL(db.dialect, query), args...)
}

func (db *storeDB) Begin() (*storeTx, error) {
	tx, err := db.raw.Begin()
	if err != nil {
		return nil, err
	}
	return &storeTx{Tx: tx, dialect: db.dialect}, nil
}

func (db *storeDB) BeginTx(ctx context.Context, options *sql.TxOptions) (*storeTx, error) {
	tx, err := db.raw.BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}
	return &storeTx{Tx: tx, dialect: db.dialect}, nil
}

type storeTx struct {
	*sql.Tx
	dialect databaseDialect
}

func (tx *storeTx) Exec(query string, args ...any) (sql.Result, error) {
	return tx.Tx.Exec(rebindSQL(tx.dialect, query), args...)
}

func (tx *storeTx) Query(query string, args ...any) (*sql.Rows, error) {
	return tx.Tx.Query(rebindSQL(tx.dialect, query), args...)
}

func (tx *storeTx) QueryRow(query string, args ...any) *sql.Row {
	return tx.Tx.QueryRow(rebindSQL(tx.dialect, query), args...)
}

func rebindSQL(dialect databaseDialect, query string) string {
	if dialect != dialectPostgres || !strings.Contains(query, "?") {
		return query
	}
	var result strings.Builder
	result.Grow(len(query) + 8)
	parameter := 1
	for _, character := range query {
		if character == '?' {
			result.WriteByte('$')
			result.WriteString(strconv.Itoa(parameter))
			parameter++
			continue
		}
		result.WriteRune(character)
	}
	return result.String()
}

const postgresSchemaVersion = 1

//go:embed postgres_schema.sql
var postgresSchemaSQL string

func openPostgresDatabase(databaseURL string) (*storeDB, error) {
	if err := ValidatePostgresDatabaseURL(databaseURL, false); err != nil {
		return nil, err
	}
	raw, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL: %w", err)
	}
	raw.SetMaxOpenConns(20)
	raw.SetMaxIdleConns(5)
	raw.SetConnMaxIdleTime(5 * time.Minute)
	raw.SetConnMaxLifetime(30 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := raw.PingContext(ctx); err != nil {
		raw.Close()
		return nil, fmt.Errorf("connect PostgreSQL: %w", err)
	}
	if err := migratePostgres(ctx, raw); err != nil {
		raw.Close()
		return nil, err
	}
	return &storeDB{raw: raw, dialect: dialectPostgres}, nil
}

// ValidatePostgresDatabaseURL checks the deployment-facing DATABASE_URL
// without opening a connection. Staging and production callers require an
// explicit TLS-only sslmode so pgx cannot fall back to plaintext.
func ValidatePostgresDatabaseURL(databaseURL string, requireTLS bool) error {
	databaseURL = strings.TrimSpace(databaseURL)
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	parsed, err := url.Parse(databaseURL)
	if err != nil {
		return errors.New("DATABASE_URL is not a valid PostgreSQL URL")
	}
	if parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
		return errors.New("DATABASE_URL must use the postgres or postgresql URL scheme")
	}
	if parsed.Hostname() == "" || strings.TrimPrefix(parsed.Path, "/") == "" {
		return errors.New("DATABASE_URL must include a host and database name")
	}
	if requireTLS {
		switch strings.ToLower(strings.TrimSpace(parsed.Query().Get("sslmode"))) {
		case "require", "verify-ca", "verify-full":
		default:
			return errors.New("staging and production DATABASE_URL must set sslmode=require, verify-ca, or verify-full")
		}
	}
	return nil
}

func migratePostgres(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("create PostgreSQL schema migrations table: %w", err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin PostgreSQL migration: %w", err)
	}
	defer tx.Rollback()
	// Serialize application instances racing during a rollout without taking a
	// lock on ordinary learner tables.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(0x4152495354554459)); err != nil {
		return fmt.Errorf("lock PostgreSQL migrations: %w", err)
	}
	var version int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&version); err != nil {
		return fmt.Errorf("read PostgreSQL schema version: %w", err)
	}
	if version > postgresSchemaVersion {
		return fmt.Errorf("PostgreSQL schema version %d is newer than supported version %d", version, postgresSchemaVersion)
	}
	if version == postgresSchemaVersion {
		return tx.Commit()
	}
	if version != 0 {
		return fmt.Errorf("missing PostgreSQL migration after version %d", version)
	}
	for _, statement := range strings.Split(postgresSchemaSQL, ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("apply PostgreSQL schema v1: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations(version, applied_at) VALUES ($1, $2)`,
		postgresSchemaVersion, formatSQLTime(time.Now().UTC()),
	); err != nil {
		return fmt.Errorf("record PostgreSQL schema v1: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit PostgreSQL schema v1: %w", err)
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && postgresError.Code == "23505" {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "unique constraint failed")
}
