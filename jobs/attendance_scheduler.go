package jobs

import (
	"log"
	"time"
	_ "time/tzdata"

	"github.com/robfig/cron/v3"
)

// StartAttendanceScheduler registers and starts attendance-related scheduled jobs.
func StartAttendanceScheduler() {
	locWIB, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		log.Fatalf("Gagal memuat zona waktu Asia/Jakarta: %v", err)
	}

	scheduler := cron.New(cron.WithLocation(locWIB))
	if _, err := scheduler.AddFunc("1 12 * * *", CheckAutoHoliday); err != nil {
		log.Fatalf("Gagal menjadwalkan pemeriksaan hari libur: %v", err)
	}
	if _, err := scheduler.AddFunc("1 17 * * *", AutoCheckout); err != nil {
		log.Fatalf("Gagal menjadwalkan auto checkout: %v", err)
	}

	scheduler.Start()
	log.Println("Scheduler absensi berjalan dengan zona waktu Asia/Jakarta")
}
