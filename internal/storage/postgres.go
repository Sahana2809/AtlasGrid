package storage

import (
	"log"
	
	"time"

	"github.com/atlasgrid/pkg/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Store struct {
	DB *gorm.DB
}

func NewStore(dsn string) (*Store, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	for i := 0; i < 5; i++ {
		err = db.AutoMigrate(&models.Job{}, &models.Task{}, &models.Worker{})
		if err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, err
	}

	log.Println("PostgreSQL database initialized and migrated successfully")
	return &Store{DB: db}, nil
}
