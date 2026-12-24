package attendanceSchedulerJobsModules

import (
	"log"
	"time"
	_ "time/tzdata"

	autoCheckoutJobsModules "app-netverse/jobs/modules/autoCheckout"
	holidayJobsModules "app-netverse/jobs/modules/holiday"

	"github.com/robfig/cron/v3"
)

var AttendanceScheduler = &attendanceScheduler{}

type attendanceScheduler struct{}

// StartAttendanceScheduler registers and starts attendance-related scheduled jobs.
func (s *attendanceScheduler) Start() {
	locWIB, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		log.Fatalf("Gagal memuat zona waktu Asia/Jakarta: %v", err)
	}

	scheduler := cron.New(cron.WithLocation(locWIB))
	if _, err := scheduler.AddFunc("1 12 * * *", holidayJobsModules.Holiday.Run); err != nil {
		log.Fatalf("Gagal menjadwalkan pemeriksaan hari libur: %v", err)
	}
	if _, err := scheduler.AddFunc("1 17 * * *", autoCheckoutJobsModules.AutoCheckout.Run); err != nil {
		log.Fatalf("Gagal menjadwalkan auto checkout: %v", err)
	}

	scheduler.Start()
	log.Println("Scheduler absensi berjalan dengan zona waktu Asia/Jakarta")
}
