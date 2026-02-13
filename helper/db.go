package helper

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"job-context-service/model"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var Pool *pgxpool.Pool

var ErrConflict = errors.New("version conflict or job not found")

func InitDB() {
	// Load .env file (optional, dev only)
	_ = godotenv.Load()

	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	var err error
	Pool, err = pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}
}

// Insert Job
func InsertJob(job *model.JobContext) error {
	_, err := Pool.Exec(context.Background(), `
		INSERT INTO job_contexts (
			job_id, project_id, user_id,
			priority, cost_limit, target,
			current_status, metadata, version,
			created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
	`, job.JobID, job.ProjectID, job.UserID, job.Priority, job.CostLimit,
		job.Target, job.CurrentStatus, job.Metadata, job.Version, job.CreatedAt, job.UpdatedAt)

	return err
}

// Get Job by ID
func GetJobByID(jobID string) (*model.JobContext, error) {
	var job model.JobContext
	row := Pool.QueryRow(context.Background(), `
		SELECT job_id, project_id, user_id, priority, cost_limit, target, current_status,
			   metadata, version, created_at, updated_at
		FROM job_contexts
		WHERE job_id=$1
	`, jobID)

	err := row.Scan(&job.JobID, &job.ProjectID, &job.UserID, &job.Priority, &job.CostLimit,
		&job.Target, &job.CurrentStatus, &job.Metadata, &job.Version, &job.CreatedAt, &job.UpdatedAt)

	if err != nil {
		return nil, err
	}
	return &job, nil
}

// Update Job Status with optimistic locking
func UpdateJobStatus(jobID string, newStatus string, version int) error {
	cmdTag, err := Pool.Exec(context.Background(), `
		UPDATE job_contexts
		SET current_status=$1, version=version+1, updated_at=$2
		WHERE job_id=$3 AND version=$4
	`, newStatus, time.Now(), jobID, version)

	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrConflict
	}

	return nil
}

func ListJobs(status, priority string) ([]model.JobContext, error) {
	query := `SELECT job_id, project_id, user_id, priority, cost_limit, target, current_status,
                 metadata, version, created_at, updated_at FROM job_contexts WHERE 1=1`
	args := []interface{}{}
	argIndex := 1

	if status != "" {
		query += " AND current_status=$" + strconv.Itoa(argIndex)
		args = append(args, status)
		argIndex++
	}
	if priority != "" {
		query += " AND priority=$" + strconv.Itoa(argIndex)
		args = append(args, priority)
		argIndex++
	}

	rows, err := Pool.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []model.JobContext
	for rows.Next() {
		var job model.JobContext
		err := rows.Scan(&job.JobID, &job.ProjectID, &job.UserID, &job.Priority, &job.CostLimit,
			&job.Target, &job.CurrentStatus, &job.Metadata, &job.Version, &job.CreatedAt, &job.UpdatedAt)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}

	return jobs, nil
}
