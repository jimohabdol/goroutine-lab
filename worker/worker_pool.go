package worker

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jimohabdol/goroutine-lab/models"
	"github.com/jimohabdol/goroutine-lab/repository"
	"github.com/jimohabdol/goroutine-lab/service"

	"github.com/go-redis/redis/v8"
)

type WorkerPool interface {
	Start(ctx context.Context, numWorkers int)
	Stop()
}

type workerPool struct {
	jobService service.JobService
	queueRepo  repository.QueueRepository
	workers    int
	wg         sync.WaitGroup
	stopChan   chan struct{}
	ctx        context.Context
	cancel     context.CancelFunc
}

func NewWorkerPool(jobService service.JobService, queueRepo repository.QueueRepository) WorkerPool {
	return &workerPool{
		jobService: jobService,
		queueRepo:  queueRepo,
		stopChan:   make(chan struct{}),
	}
}

func (wp *workerPool) Start(ctx context.Context, numWorkers int) {
	wp.ctx, wp.cancel = context.WithCancel(ctx)

	if numWorkers <= 0 {
		log.Println("Starting with 1 worker")
		numWorkers = 1
	}

	wp.workers = numWorkers

	log.Printf("Starting %d workers", numWorkers)

	wp.wg.Add(1)
	go wp.processDelayedJobs()

	wp.wg.Add(1)
	go wp.recoverPendingJobs()

	for i := 0; i < numWorkers; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}
}

func (wp *workerPool) Stop() {
	log.Println("Stopping worker pool...")
	close(wp.stopChan)
	if wp.cancel != nil {
		wp.cancel()
	}
	wp.wg.Wait()
	log.Println("All workers stopped")
}

// processes jobs from the Redis queue
func (wp *workerPool) worker(id int) {
	defer wp.wg.Done()

	for {
		select {
		case <-wp.stopChan:
			log.Printf("Worker %d stopping", id)
			return
		case <-wp.ctx.Done():
			log.Printf("Worker %d stopping (context cancelled)", id)
			return
		default:
			// blocking pop from Redis queue (waits up to 1 second)
			jobID, err := wp.queueRepo.Pop(1 * time.Second)
			if err != nil {
				// real error
				if err != redis.Nil {
					log.Printf("Worker %d: Queue error: %v", id, err)
				}
				continue
			}
			if jobID == "" {
				// timeout continue loop
				continue
			}

			log.Printf("Worker %d processing job %s", id, jobID)
			wp.processJob(jobID, id)
		}
	}
}

// processes a single job
func (wp *workerPool) processJob(jobID string, workerID int) {
	// fetch job from PostgreSQL
	job, err := wp.jobService.GetJob(jobID)
	if err != nil {
		log.Printf("Worker %d: Failed to fetch job %s: %v", workerID, jobID, err)
		return
	}

	if err := wp.jobService.UpdateJobStatus(jobID, models.StatusProcessing); err != nil {
		log.Printf("Worker %d: Failed to update job status: %v", workerID, err)
		return
	}

	result, err := wp.executeJob(job)
	if err != nil {
		log.Printf("Worker %d: Job %s failed: %v", workerID, jobID, err)

		job.RetryCount++
		if job.RetryCount < job.MaxRetries {
			delay := time.Duration(job.RetryCount) * 5 * time.Second
			if err := wp.queueRepo.PushDelayed(jobID, delay); err != nil {
				log.Printf("Worker %d: Failed to schedule retry: %v", workerID, err)
			}
			wp.jobService.UpdateJobStatus(jobID, models.StatusPending)
		} else {
			wp.jobService.UpdateJobError(jobID, err.Error())
		}
		return
	}

	if err := wp.jobService.UpdateJobResults(jobID, result); err != nil {
		log.Printf("Worker %d: Failed to update job results: %v", workerID, err)
		return
	}

	log.Printf("Worker %d: Job %s completed successfully", workerID, jobID)
}

func (wp *workerPool) executeJob(job *models.Job) (string, error) {
	attrs, err := models.ParseAttributes(job.Attributes)
	if err != nil {
		return "", fmt.Errorf("failed to parse attributes: %w", err)
	}

	switch job.Type {
	case models.JobTypeEmail:
		return wp.sendEmail(attrs.Email, attrs.Subject, attrs.Body)
	case models.JobTypeSMS:
		return wp.sendSMS(attrs.PhoneNumber, attrs.Message)
	case models.JobTypePushNotification:
		return wp.sendPushNotification(attrs.DeviceToken, attrs.Message)
	default:
		return "", fmt.Errorf("unknown job type: %s", job.Type)
	}
}

func (wp *workerPool) processDelayedJobs() {
	defer wp.wg.Done()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-wp.stopChan:
			return
		case <-wp.ctx.Done():
			return
		case <-ticker.C:
			ready, err := wp.queueRepo.GetDelayedReady()
			if err != nil {
				log.Printf("Error getting delayed jobs: %v", err)
				continue
			}

			for _, jobID := range ready {
				if err := wp.queueRepo.Push(jobID); err != nil {
					log.Printf("Failed to re-queue delayed job %s: %v", jobID, err)
				}
			}
		}
	}
}

// picks up stuck pending jobs from PostgreSQL and requeues them
func (wp *workerPool) recoverPendingJobs() {
	defer wp.wg.Done()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	wp.recoverPendingJobsOnce()

	for {
		select {
		case <-wp.stopChan:
			return
		case <-wp.ctx.Done():
			return
		case <-ticker.C:
			wp.recoverPendingJobsOnce()
		}
	}
}

func (wp *workerPool) recoverPendingJobsOnce() {
	requeued, err := wp.jobService.RequeuePendingJobs()
	if err != nil {
		log.Printf("Error recovering pending jobs: %v", err)
		return
	}
	if requeued > 0 {
		log.Printf("Recovered and re-queued %d pending job(s)", requeued)
	}
}

func (wp *workerPool) sendEmail(email, subject, body string) (string, error) {
	time.Sleep(1 * time.Second) // simulate work
	return fmt.Sprintf("Email sent to %s with subject: %s", email, subject), nil
}

func (wp *workerPool) sendSMS(phoneNumber, message string) (string, error) {
	time.Sleep(1 * time.Second) // simulate work
	return fmt.Sprintf("SMS sent to %s", phoneNumber), nil
}

func (wp *workerPool) sendPushNotification(deviceToken, message string) (string, error) {
	time.Sleep(1 * time.Second) // simulate work
	return fmt.Sprintf("Push notification sent to %s", deviceToken), nil
}
