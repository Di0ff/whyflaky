package history

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type TestRun struct {
	ID             int64     `json:"id"`
	ProjectID      string    `json:"project_id"`
	TestName       string    `json:"test_name"`
	Status         string    `json:"status"`
	CommitSHA      string    `json:"commit_sha,omitempty"`
	Branch         string    `json:"branch,omitempty"`
	OS             string    `json:"os,omitempty"`
	Framework      string    `json:"framework,omitempty"`
	DurationMs     int       `json:"duration_ms,omitempty"`
	ErrorMessage   string    `json:"error_message,omitempty"`
	ExecutionOrder int       `json:"execution_order,omitempty"`
	SuiteID        string    `json:"suite_id,omitempty"`
	Timestamp      time.Time `json:"timestamp"`
}

type Stats struct {
	TestName         string    `json:"test_name"`
	TotalRuns        int       `json:"total_runs"`
	PassedRuns       int       `json:"passed_runs"`
	FailedRuns       int       `json:"failed_runs"`
	SkippedRuns      int       `json:"skipped_runs"`
	FailureRate      float64   `json:"failure_rate"`
	FlakyScore       float64   `json:"flaky_score"`
	FirstSeen        time.Time `json:"first_seen"`
	LastSeen         time.Time `json:"last_seen"`
	AvgDurationMs    int       `json:"avg_duration_ms"`
	LastStatus       string    `json:"last_status"`
	ConsecutiveFails int       `json:"consecutive_fails"`
}

type LocalStorage struct {
	db *sql.DB
}

func NewLocalStorage(dbPath string) (*LocalStorage, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0750); err != nil {
		return nil, fmt.Errorf("failed to create history directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return nil, fmt.Errorf("failed to enable WAL: %w", err)
	}

	schema := `
		CREATE TABLE IF NOT EXISTS test_runs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id TEXT NOT NULL,
			test_name TEXT NOT NULL,
			status TEXT NOT NULL CHECK (status IN ('pass', 'fail', 'skip')),
			commit_sha TEXT,
			branch TEXT,
			os TEXT,
			framework TEXT,
			duration_ms INTEGER,
			error_message TEXT,
			execution_order INTEGER,
			suite_id TEXT,
			timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_test_runs_project_test
			ON test_runs(project_id, test_name, timestamp DESC);

		CREATE INDEX IF NOT EXISTS idx_test_runs_timestamp
			ON test_runs(timestamp DESC);

		CREATE INDEX IF NOT EXISTS idx_test_runs_suite
			ON test_runs(suite_id, execution_order);
	`

	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	_, _ = db.Exec("ALTER TABLE test_runs ADD COLUMN execution_order INTEGER")
	_, _ = db.Exec("ALTER TABLE test_runs ADD COLUMN suite_id TEXT")

	return &LocalStorage{db: db}, nil
}

func (s *LocalStorage) Save(run *TestRun) error {
	if run.Timestamp.IsZero() {
		run.Timestamp = time.Now()
	}

	query := `
		INSERT INTO test_runs (
			project_id, test_name, status, commit_sha,
			branch, os, framework, duration_ms, error_message,
			execution_order, suite_id, timestamp
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := s.db.Exec(
		query,
		run.ProjectID,
		run.TestName,
		run.Status,
		nullString(run.CommitSHA),
		nullString(run.Branch),
		nullString(run.OS),
		nullString(run.Framework),
		nullInt(run.DurationMs),
		nullString(run.ErrorMessage),
		nullInt(run.ExecutionOrder),
		nullString(run.SuiteID),
		run.Timestamp,
	)

	if err != nil {
		return fmt.Errorf("failed to save test run: %w", err)
	}

	id, err := result.LastInsertId()
	if err == nil {
		run.ID = id
	}

	return nil
}

func (s *LocalStorage) GetRuns(projectID, testName string, limit int) ([]TestRun, error) {
	query := `
		SELECT id, project_id, test_name, status, commit_sha,
		       branch, os, framework, duration_ms, error_message,
		       execution_order, suite_id, timestamp
		FROM test_runs
		WHERE project_id = ? AND test_name = ?
		ORDER BY timestamp DESC
		LIMIT ?
	`

	rows, err := s.db.Query(query, projectID, testName, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query test runs: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: failed to close rows: %v\n", closeErr)
		}
	}()

	var runs []TestRun
	for rows.Next() {
		var run TestRun
		var commitSHA, branch, os, framework, errorMessage, suiteID sql.NullString
		var durationMs, executionOrder sql.NullInt64

		err := rows.Scan(
			&run.ID,
			&run.ProjectID,
			&run.TestName,
			&run.Status,
			&commitSHA,
			&branch,
			&os,
			&framework,
			&durationMs,
			&errorMessage,
			&executionOrder,
			&suiteID,
			&run.Timestamp,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan test run: %w", err)
		}

		run.CommitSHA = commitSHA.String
		run.Branch = branch.String
		run.OS = os.String
		run.Framework = framework.String
		run.ErrorMessage = errorMessage.String
		run.SuiteID = suiteID.String
		if durationMs.Valid {
			run.DurationMs = int(durationMs.Int64)
		}
		if executionOrder.Valid {
			run.ExecutionOrder = int(executionOrder.Int64)
		}

		runs = append(runs, run)
	}

	return runs, nil
}

func (s *LocalStorage) GetSuiteRuns(projectID, suiteID string) ([]TestRun, error) {
	query := `
		SELECT id, project_id, test_name, status, commit_sha,
		       branch, os, framework, duration_ms, error_message,
		       execution_order, suite_id, timestamp
		FROM test_runs
		WHERE project_id = ? AND suite_id = ?
		ORDER BY execution_order ASC
	`

	rows, err := s.db.Query(query, projectID, suiteID)
	if err != nil {
		return nil, fmt.Errorf("failed to query suite runs: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: failed to close rows: %v\n", closeErr)
		}
	}()

	var runs []TestRun
	for rows.Next() {
		var run TestRun
		var commitSHA, branch, os, framework, errorMessage, suiteID sql.NullString
		var durationMs, executionOrder sql.NullInt64

		err := rows.Scan(
			&run.ID,
			&run.ProjectID,
			&run.TestName,
			&run.Status,
			&commitSHA,
			&branch,
			&os,
			&framework,
			&durationMs,
			&errorMessage,
			&executionOrder,
			&suiteID,
			&run.Timestamp,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan suite run: %w", err)
		}

		run.CommitSHA = commitSHA.String
		run.Branch = branch.String
		run.OS = os.String
		run.Framework = framework.String
		run.ErrorMessage = errorMessage.String
		run.SuiteID = suiteID.String
		if durationMs.Valid {
			run.DurationMs = int(durationMs.Int64)
		}
		if executionOrder.Valid {
			run.ExecutionOrder = int(executionOrder.Int64)
		}

		runs = append(runs, run)
	}

	return runs, nil
}

func (s *LocalStorage) GetAllSuiteIDs(projectID string) ([]string, error) {
	query := `
		SELECT suite_id
		FROM test_runs
		WHERE project_id = ? AND suite_id IS NOT NULL AND suite_id != ''
		GROUP BY suite_id
		ORDER BY MAX(timestamp) DESC
		LIMIT 100
	`

	rows, err := s.db.Query(query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to query suite IDs: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: failed to close rows: %v\n", closeErr)
		}
	}()

	var suiteIDs []string
	for rows.Next() {
		var suiteID string
		if err := rows.Scan(&suiteID); err != nil {
			return nil, fmt.Errorf("failed to scan suite ID: %w", err)
		}
		suiteIDs = append(suiteIDs, suiteID)
	}

	return suiteIDs, nil
}

func (s *LocalStorage) GetAllTestNames(projectID string) ([]string, error) {
	query := `
		SELECT DISTINCT test_name
		FROM test_runs
		WHERE project_id = ?
		ORDER BY test_name ASC
	`

	rows, err := s.db.Query(query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to query test names: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: failed to close rows: %v\n", closeErr)
		}
	}()

	var testNames []string
	for rows.Next() {
		var testName string
		if err := rows.Scan(&testName); err != nil {
			return nil, fmt.Errorf("failed to scan test name: %w", err)
		}
		testNames = append(testNames, testName)
	}

	return testNames, nil
}

func (s *LocalStorage) GetStats(projectID, testName string) (*Stats, error) {
	query := `
		SELECT
			COUNT(*) as total_runs,
			COALESCE(SUM(CASE WHEN status = 'pass' THEN 1 ELSE 0 END), 0) as passed_runs,
			COALESCE(SUM(CASE WHEN status = 'fail' THEN 1 ELSE 0 END), 0) as failed_runs,
			COALESCE(SUM(CASE WHEN status = 'skip' THEN 1 ELSE 0 END), 0) as skipped_runs,
			MIN(timestamp) as first_seen,
			MAX(timestamp) as last_seen,
			COALESCE(AVG(duration_ms), 0) as avg_duration
		FROM test_runs
		WHERE project_id = ? AND test_name = ?
	`

	var stats Stats
	var avgDuration float64

	err := s.db.QueryRow(query, projectID, testName).Scan(
		&stats.TotalRuns,
		&stats.PassedRuns,
		&stats.FailedRuns,
		&stats.SkippedRuns,
		&stats.FirstSeen,
		&stats.LastSeen,
		&avgDuration,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to query stats: %w", err)
	}

	stats.TestName = testName
	stats.AvgDurationMs = int(avgDuration)

	if stats.TotalRuns > 0 {
		stats.FailureRate = float64(stats.FailedRuns) / float64(stats.TotalRuns)
	}

	lastStatusQuery := `
		SELECT status
		FROM test_runs
		WHERE project_id = ? AND test_name = ?
		ORDER BY timestamp DESC
		LIMIT 1
	`
	_ = s.db.QueryRow(lastStatusQuery, projectID, testName).Scan(&stats.LastStatus)

	stats.ConsecutiveFails = s.getConsecutiveFails(projectID, testName)
	stats.FlakyScore = calculateFlakyScore(&stats)

	return &stats, nil
}

func (s *LocalStorage) getConsecutiveFails(projectID, testName string) int {
	query := `
		SELECT status
		FROM test_runs
		WHERE project_id = ? AND test_name = ?
		ORDER BY timestamp DESC
	`

	rows, err := s.db.Query(query, projectID, testName)
	if err != nil {
		return 0
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: failed to close rows: %v\n", closeErr)
		}
	}()

	count := 0
	for rows.Next() {
		var status string
		if err := rows.Scan(&status); err != nil {
			break
		}
		if status == "fail" {
			count++
		} else {
			break
		}
	}

	return count
}

func calculateFlakyScore(stats *Stats) float64 {
	if stats.TotalRuns < 3 {
		return 0.0
	}

	if stats.FailureRate < 0.05 || stats.FailureRate > 0.95 {
		return 0.0
	}

	deviation := abs(stats.FailureRate - 0.5)
	baseScore := 1.0 - (4.0 * deviation * deviation)

	if stats.ConsecutiveFails > 0 && stats.ConsecutiveFails < stats.TotalRuns/2 {
		baseScore += 0.1
	}

	if stats.ConsecutiveFails >= stats.TotalRuns/2 || stats.ConsecutiveFails == 0 {
		baseScore *= 0.5
	}

	if baseScore < 0.0 {
		baseScore = 0.0
	}
	if baseScore > 1.0 {
		baseScore = 1.0
	}

	return float64(int(baseScore*10000)) / 10000
}

func (s *LocalStorage) DeleteOldRuns(olderThan time.Duration) (int, error) {
	cutoff := time.Now().Add(-olderThan)

	query := `DELETE FROM test_runs WHERE timestamp < ?`
	result, err := s.db.Exec(query, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to delete old runs: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get affected rows: %w", err)
	}

	return int(affected), nil
}

func (s *LocalStorage) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func nullString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func nullInt(i int) interface{} {
	if i == 0 {
		return nil
	}
	return i
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
