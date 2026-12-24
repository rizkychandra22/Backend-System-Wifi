package autoCheckoutJobsModules

import (
	"context"
	"log"
	"time"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/query"
)

var AutoCheckout = &autoCheckout{}

type autoCheckout struct{}

func (j *autoCheckout) Run() {
	locWIB, _ := time.LoadLocation("Asia/Jakarta")
	now := time.Now().In(locWIB)
	dateStr := now.Format("2006-01-02")
	autoCheckoutTime := time.Date(now.Year(), now.Month(), now.Day(), 17, 0, 0, 0, locWIB)

	q := query.Use(config.DB)
	_, err := q.Attendance.WithContext(context.Background()).
		Where(q.Attendance.Date.Eq(dateStr), q.Attendance.Status.Eq(constants.AttendanceStatusProcess)).
		UpdateSimple(
			q.Attendance.Status.Value(constants.AttendanceStatusPresent),
			q.Attendance.ClockOut.Value(autoCheckoutTime),
		)
	if err != nil {
		log.Printf("Gagal menjalankan auto absen keluar: %v", err)
		return
	}
	log.Println("Proses auto absen keluar pada jam 17:00 selesai")
}
