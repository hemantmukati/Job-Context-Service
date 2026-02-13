package controller

import (
	"net/http"
	"time"

	"job-context-service/helper"
	"job-context-service/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateJob endpoint
func CreateJob(c *gin.Context) {
	var job model.JobContext
	if err := c.ShouldBindJSON(&job); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if job.JobID == uuid.Nil {
		job.JobID = uuid.New()
	}
	job.CurrentStatus = "queued"
	job.CreatedAt = time.Now()
	job.UpdatedAt = time.Now()
	job.Version = 1

	if err := helper.InsertJob(&job); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, job)
}

// GetJob endpoint
func GetJob(c *gin.Context) {
	jobID := c.Param("job_id")
	job, err := helper.GetJobByID(jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}
	c.JSON(http.StatusOK, job)
}

// UpdateJobStatus endpoint
func UpdateJobStatus(c *gin.Context) {
	jobID := c.Param("job_id")
	var req struct {
		NewStatus string `json:"new_status"`
		Version   int    `json:"version"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := helper.UpdateJobStatus(jobID, req.NewStatus, req.Version); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

// ListJobs endpoint
func ListJobs(c *gin.Context) {
	status := c.Query("status")
	priority := c.Query("priority")

	jobs, err := helper.ListJobs(status, priority)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, jobs)
}
