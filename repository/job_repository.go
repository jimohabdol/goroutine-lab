package repository

import (
	"gorm.io/gorm"

	"github.com/jimohabdol/goroutine-lab/models"
)

type JobRepository interface {
	CreateJob(job *models.Job) error
	GetJob(id string) (*models.Job, error)
	GetAllJobs() ([]*models.Job, error)
	GetPendingJobs() ([]*models.Job, error)
	UpdateJob(job *models.Job) error
	DeleteJob(id string) error
}

type jobRepository struct {
	db *gorm.DB
}

func NewJobRespository(db *gorm.DB) JobRepository {
	return &jobRepository{
		db: db,
	}
}

func (r *jobRepository) CreateJob(job *models.Job) error {
	return r.db.Create(job).Error
}

func (r *jobRepository) GetJob(jobId string) (*models.Job, error) {
	var job models.Job

	if err := r.db.Where("id = ?", jobId).First(&job).Error; err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *jobRepository) UpdateJob(job *models.Job) error {
	if err := r.db.Save(job).Error; err != nil {
		return err
	}
	return nil
}

func (r *jobRepository) GetAllJobs() ([]*models.Job, error) {
	var jobs []*models.Job
	if err := r.db.Find(&jobs).Error; err != nil {
		return nil, err
	}
	return jobs, nil
}

func (r *jobRepository) GetPendingJobs() ([]*models.Job, error) {
	var jobs []*models.Job
	if err := r.db.Where("status = ?", models.StatusPending).Find(&jobs).Error; err != nil {
		return nil, err
	}
	return jobs, nil
}

func (r *jobRepository) DeleteJob(jobId string) error {
	if err := r.db.Where("id = ?", jobId).Delete(&models.Job{}).Error; err != nil {
		return err
	}
	return nil
}
