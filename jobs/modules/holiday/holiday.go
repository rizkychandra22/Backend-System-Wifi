package holidayJobsModules

import (
	"context"
	"log"
	"time"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
)

var Holiday = &holiday{}

type holiday struct{}

func (j *holiday) Run() {
	locWIB, _ := time.LoadLocation("Asia/Jakarta")
	dateStr := time.Now().In(locWIB).Format("2006-01-02")

	q := query.Use(config.DB)
	ctx := context.Background()

	count, err := q.Attendance.WithContext(ctx).
		Where(q.Attendance.Date.Eq(dateStr), q.Attendance.Status.Neq(constants.AttendanceStatusHoliday)).
		Count()
	if err != nil {
		log.Printf("Gagal memeriksa data absensi untuk auto libur: %v", err)
		return
	}

	if count == 0 {
		users, err := q.User.WithContext(ctx).
			Where(q.User.Role.Eq(string(constants.RoleEmployee))).
			Find()
		if err != nil {
			log.Printf("Gagal mengambil daftar karyawan untuk auto libur: %v", err)
			return
		}

		for _, u := range users {
			uid := u.ID

			existingCount, err := q.Attendance.WithContext(ctx).
				Where(q.Attendance.UserID.Eq(uid), q.Attendance.Date.Eq(dateStr)).
				Count()
			if err != nil {
				log.Printf("Gagal memeriksa absensi karyawan %d: %v", uid, err)
				continue
			}

			if existingCount == 0 {
				grade := "-"
				holiday := models.Attendance{
					UserID: &uid,
					Date:   dateStr,
					Status: constants.AttendanceStatusHoliday,
					Grade:  &grade,
				}
				if err := q.Attendance.WithContext(ctx).Create(&holiday); err != nil {
					log.Printf("Gagal mencatat absensi libur karyawan %d: %v", uid, err)
				}
			}
		}
		log.Println("Hari ini dinyatakan Libur untuk semua karyawan oleh Sistem")
	}
}
