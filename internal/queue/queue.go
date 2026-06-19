package queue

import (
	"database/sql"
	"time"

	"github.com/atlasgrid/pkg/models"
	"gorm.io/gorm"
)

const LeaseDuration = 30 * time.Second

// EnqueueTask adds a new task to the queue
func EnqueueTask(db *gorm.DB, task *models.Task) error {
	task.State = "PENDING"
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()
	return db.Create(task).Error
}

// PullTask is called by a worker to claim the highest priority available task
func PullTask(db *gorm.DB, workerID string, cpuAvail, ramAvail int) (*models.Task, error) {
	var task models.Task

	err := db.Transaction(func(tx *gorm.DB) error {
		// PostgreSQL specific query to lock a row concurrently without blocking other workers
		// We only pull PENDING tasks that fit the worker's resources
		result := tx.Raw(`
			SELECT * FROM tasks 
			WHERE state = 'PENDING' 
			  AND cpu_req <= ? 
			  AND ram_req <= ?
			ORDER BY priority DESC, created_at ASC 
			LIMIT 1 
			FOR UPDATE SKIP LOCKED
		`, cpuAvail, ramAvail).Scan(&task)

		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return sql.ErrNoRows // No tasks available
		}

		// Mark task as leased
		task.State = "LEASED"
		task.WorkerID = workerID
		task.LeaseExpiresAt = time.Now().Add(LeaseDuration)
		task.UpdatedAt = time.Now()

		return tx.Save(&task).Error
	})

	if err != nil {
		return nil, err
	}

	return &task, nil
}

// RenewLease is called when a worker heartbeats or explicitly renews its task lease
func RenewLease(db *gorm.DB, taskID string, workerID string) error {
	return db.Model(&models.Task{}).
		Where("id = ? AND worker_id = ? AND state = 'LEASED'", taskID, workerID).
		Updates(map[string]interface{}{
			"lease_expires_at": time.Now().Add(LeaseDuration),
			"updated_at":       time.Now(),
		}).Error
}

// MarkTaskCompleted updates the task state upon completion
func MarkTaskCompleted(db *gorm.DB, taskID string, workerID string, resultData string) error {
	return db.Model(&models.Task{}).
		Where("id = ? AND worker_id = ?", taskID, workerID).
		Updates(map[string]interface{}{
			"state":       "COMPLETED",
			"result_data": resultData,
			"updated_at":  time.Now(),
		}).Error
}

// MarkTaskFailed updates the task state to FAILED or PENDING depending on retry limit
func MarkTaskFailed(db *gorm.DB, taskID string, workerID string, errorMessage string, maxRetries int) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var t models.Task
		if err := tx.First(&t, "id = ? AND worker_id = ?", taskID, workerID).Error; err != nil {
			return err
		}

		t.RetryCount++
		t.ErrorMessage = errorMessage
		t.UpdatedAt = time.Now()

		if t.RetryCount >= maxRetries {
			t.State = "FAILED"
		} else {
			// Ready to be picked up again
			t.State = "PENDING"
			t.WorkerID = "" 
		}

		return tx.Save(&t).Error
	})
}
