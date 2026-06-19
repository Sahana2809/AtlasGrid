package models

import (
	"time"
)

type TaskType string

const (
	EmbeddingGeneration TaskType = "embedding-generation"
	ImageInference      TaskType = "image-inference"
	PDFProcessing       TaskType = "pdf-processing"
	VideoTranscoding    TaskType = "video-transcoding"
	GenericTask         TaskType = "generic"
)

type Job struct {
	ID        string    `gorm:"primaryKey"`
	Type      string
	Priority  int
	Payload   string    `gorm:"type:text"`
	State     string    // PENDING, RUNNING, COMPLETED, FAILED
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Task struct {
	ID           string    `gorm:"primaryKey"`
	JobID        string    `gorm:"index"`
	Type         TaskType
	Payload      string    `gorm:"type:text"`
	CPUReq       int       // CPU cores requested
	RAMReq       int       // MB of RAM requested
	Priority     int
	State        string    // PENDING, RUNNING, COMPLETED, FAILED
	WorkerID     string    `gorm:"index"` // Assigned worker
	ResultData     string    `gorm:"type:text"`
	ErrorMessage   string    `gorm:"type:text"`
	RetryCount     int
	LeaseExpiresAt time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type Worker struct {
	ID            string    `gorm:"primaryKey"`
	Hostname      string
	CPUAvail      int
	RAMAvail      int
	State         string    // ACTIVE, DEAD
	LastHeartbeat time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
