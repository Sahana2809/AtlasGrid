package recovery

import (
	"log"
	"time"

	"github.com/atlasgrid/pkg/models"
	"gorm.io/gorm"
)

// LeaseSweeper periodically checks the database for tasks in LEASED state
// where the lease expiration time has passed, and transitions them back to PENDING.
type LeaseSweeper struct {
	db       *gorm.DB
	interval time.Duration
}

func NewLeaseSweeper(db *gorm.DB, interval time.Duration) *LeaseSweeper {
	return &LeaseSweeper{
		db:       db,
		interval: interval,
	}
}

func (ls *LeaseSweeper) Start() {
	go ls.sweepLoop()
}

func (ls *LeaseSweeper) sweepLoop() {
	ticker := time.NewTicker(ls.interval)
	defer ticker.Stop()

	for range ticker.C {
		ls.reclaimExpiredLeases()
	}
}

func (ls *LeaseSweeper) reclaimExpiredLeases() {
	now := time.Now()
	
	// Atomic UPDATE for all expired leases. We avoid SELECTing them first
	// to prevent race conditions and reduce database round-trips.
	result := ls.db.Model(&models.Task{}).
		Where("state = 'LEASED' AND lease_expires_at < ?", now).
		Updates(map[string]interface{}{
			"state":      "PENDING",
			"worker_id":  "",
			"updated_at": now,
		})

	if result.Error != nil {
		log.Printf("Error reclaiming expired leases: %v", result.Error)
		return
	}

	if result.RowsAffected > 0 {
		log.Printf("Reclaimed %d tasks with expired leases", result.RowsAffected)
	}
}
