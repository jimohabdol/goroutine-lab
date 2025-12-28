package service

import (
	"fmt"
	"log"
	"time"

	"github.com/jimohabdol/goroutine-lab/models"
	"github.com/jimohabdol/goroutine-lab/repository"
)

type JobService interface {
	EnqueueJob(jobType string, attributes models.JobAttributes) (*models.Job, error)
	GetJob(jobID string) (*models.Job, error)
	GetAllJobs() ([]*models.Job, error)
	GetPendingJobs() ([]*models.Job, error)
	RequeuePendingJobs() (int, error)
	UpdateJobStatus(jobID, status string) error
	UpdateJobResults(jobID, results string) error
	UpdateJobError(jobID, errorMsg string) error
}

type jobService struct {
	jobRepo   repository.JobRepository
	queueRepo repository.QueueRepository
}

func NewJobService(jobRepo repository.JobRepository, queueRepo repository.QueueRepository) JobService {
	return &jobService{
		jobRepo:   jobRepo,
		queueRepo: queueRepo,
	}
}

func (s *jobService) EnqueueJob(jobType string, attributes models.JobAttributes) (*models.Job, error) {
	job := models.NewJob(jobType, attributes)

	if err := s.jobRepo.CreateJob(job); err != nil {
		return nil, fmt.Errorf("failed to create job in database: %w", err)
	}

	if err := s.queueRepo.Push(job.ID); err != nil {
		return nil, fmt.Errorf("failed to push job to queue: %w", err)
	}

	return job, nil
}

func (s *jobService) GetJob(jobID string) (*models.Job, error) {
	return s.jobRepo.GetJob(jobID)
}

func (s *jobService) GetAllJobs() ([]*models.Job, error) {
	return s.jobRepo.GetAllJobs()
}

func (s *jobService) GetPendingJobs() ([]*models.Job, error) {
	return s.jobRepo.GetPendingJobs()
}

func (s *jobService) RequeuePendingJobs() (int, error) {
	pendingJobs, err := s.jobRepo.GetPendingJobs()
	if err != nil {
		return 0, fmt.Errorf("failed to get pending jobs: %w", err)
	}

	requeued := 0
	for _, job := range pendingJobs {
		if err := s.queueRepo.Push(job.ID); err != nil {
			log.Printf("Failed to re-queue job %s: %v", job.ID, err)
			continue
		}
		requeued++
	}

	return requeued, nil
}

func (s *jobService) UpdateJobStatus(jobID, status string) error {
	job, err := s.jobRepo.GetJob(jobID)
	if err != nil {
		return err
	}
	job.Status = status
	job.UpdatedAt = time.Now()
	return s.jobRepo.UpdateJob(job)
}

func (s *jobService) UpdateJobResults(jobID, results string) error {
	job, err := s.jobRepo.GetJob(jobID)
	if err != nil {
		return err
	}
	job.Results = results
	job.Status = models.StatusCompleted
	now := time.Now()
	job.CompletedAt = &now
	job.UpdatedAt = time.Now()
	return s.jobRepo.UpdateJob(job)
}

func (s *jobService) UpdateJobError(jobID, errorMsg string) error {
	job, err := s.jobRepo.GetJob(jobID)
	if err != nil {
		return err
	}
	job.Error = errorMsg
	job.Status = models.StatusFailed
	job.UpdatedAt = time.Now()
	return s.jobRepo.UpdateJob(job)
}
