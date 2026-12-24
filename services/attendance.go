package services

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto/modules"
	"app-netverse/utils"

	"gorm.io/gorm"
)

var locWIB *time.Location

func init() {
	var err error
	locWIB, err = time.LoadLocation("Asia/Jakarta")
	if err != nil {
		locWIB = time.FixedZone("WIB", 7*3600)
	}
}

// Haversine formula to calculate distance between two coordinates in meters
func haversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000 // Earth radius in meters

	dLat := (lat2 - lat1) * (math.Pi / 180.0)
	dLon := math.Remainder(lon2-lon1, 360) * (math.Pi / 180.0)

	lat1Rad := lat1 * (math.Pi / 180.0)
	lat2Rad := lat2 * (math.Pi / 180.0)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(lat1Rad)*math.Cos(lat2Rad)
	if a < 0 {
		a = 0
	} else if a > 1 {
		a = 1
	}
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

func validateGPSCoordinates(lat, lng float64) *utils.AppError {
	if math.IsNaN(lat) || math.IsInf(lat, 0) || math.IsNaN(lng) || math.IsInf(lng, 0) ||
		lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return utils.NewAppError(http.StatusBadRequest, "Koordinat GPS tidak valid")
	}
	return nil
}

func ClockIn(userID float64, lat, lng float64) (*models.Attendance, *utils.AppError) {
	if appErr := validateGPSCoordinates(lat, lng); appErr != nil {
		return nil, appErr
	}

	now := time.Now().In(locWIB)
	dateStr := now.Format("2006-01-02")

	// Cek apakah hari ini libur otomatis
	q := query.Use(config.DB)
	ctx := context.Background()
	if _, err := q.Attendance.WithContext(ctx).
		Where(q.Attendance.Date.Eq(dateStr), q.Attendance.Status.Eq(constants.AttendanceStatusHoliday)).First(); err == nil {
		return nil, utils.NewAppError(http.StatusForbidden, "Hari ini sudah dinyatakan libur karena tidak ada yang absen masuk hingga jam 12:00")
	}

	// Cek apakah sudah absen hari ini
	if _, err := q.Attendance.WithContext(ctx).
		Where(q.Attendance.UserID.Eq(int64(userID)), q.Attendance.Date.Eq(dateStr)).First(); err == nil {
		return nil, utils.NewAppError(http.StatusConflict, "Anda sudah melakukan absen hari ini")
	}

	// Batas absen masuk adalah jam 12:00
	time1200 := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, locWIB)
	if now.After(time1200) {
		return nil, utils.NewAppError(http.StatusForbidden, "Batas waktu absen masuk telah lewat (12:00)")
	}

	// Validasi Jarak (maksimal 100 meter dari kantor)
	officeLat := -7.033562
	officeLng := 106.949204
	// officeLat := -6.926958
	// officeLng := 106.908998
	distance := haversineDistance(officeLat, officeLng, lat, lng)
	if distance > 100 {
		return nil, utils.NewAppError(http.StatusForbidden, "Anda berada di luar area kantor (jarak > 100 meter)")
	}

	// Tentukan Grade
	var grade string
	time750 := time.Date(now.Year(), now.Month(), now.Day(), 7, 50, 0, 0, locWIB)
	time800 := time.Date(now.Year(), now.Month(), now.Day(), 8, 0, 0, 0, locWIB)
	time810 := time.Date(now.Year(), now.Month(), now.Day(), 8, 10, 0, 0, locWIB)

	if now.Before(time750) || now.Equal(time750) {
		grade = "Disiplin"
	} else if (now.After(time750) && now.Before(time800)) || now.Equal(time800) {
		grade = "Tepat Waktu"
	} else if (now.After(time800) && now.Before(time810)) || now.Equal(time810) {
		grade = "Toleransi Terlambat"
	} else {
		grade = "Terlambat"
	}

	uid := int64(userID)
	gradeValue := grade
	attendance := models.Attendance{
		UserID:     &uid,
		Date:       dateStr,
		ClockIn:    &now,
		Grade:      &gradeValue,
		ClockInLat: &lat,
		ClockInLng: &lng,
		Status:     constants.AttendanceStatusProcess,
	}

	if err := q.Attendance.WithContext(ctx).Create(&attendance); err != nil {
		errLower := strings.ToLower(err.Error())
		if strings.Contains(errLower, "duplicate") || strings.Contains(errLower, "unique") {
			return nil, utils.NewAppError(http.StatusConflict, "Anda sudah melakukan absen hari ini")
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat absen masuk")
	}

	return &attendance, nil
}

func ClockOut(userID float64, lat, lng float64) (*models.Attendance, *utils.AppError) {
	if appErr := validateGPSCoordinates(lat, lng); appErr != nil {
		return nil, appErr
	}

	now := time.Now().In(locWIB)
	dateStr := now.Format("2006-01-02")

	q := query.Use(config.DB)
	attendance, err := q.Attendance.WithContext(context.Background()).
		Where(q.Attendance.UserID.Eq(int64(userID)), q.Attendance.Date.Eq(dateStr), q.Attendance.Status.Eq(constants.AttendanceStatusProcess)).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Anda belum melakukan absen masuk hari ini")
	}

	if attendance.ClockOut != nil {
		return nil, utils.NewAppError(http.StatusConflict, "Anda sudah melakukan absen keluar hari ini")
	}

	// Jam keluar harus antara 16:00 sampai 17:00
	time1600 := time.Date(now.Year(), now.Month(), now.Day(), 16, 0, 0, 0, locWIB)
	time1700 := time.Date(now.Year(), now.Month(), now.Day(), 17, 0, 0, 0, locWIB)

	if now.Before(time1600) {
		return nil, utils.NewAppError(http.StatusForbidden, "Absen keluar hanya dapat dilakukan mulai jam 16:00")
	}
	if now.After(time1700) {
		return nil, utils.NewAppError(http.StatusForbidden, "Batas waktu absen keluar (17:00) telah lewat. Sistem akan otomatis mencatat absen keluar Anda.")
	}

	// Validasi Jarak
	officeLat := -7.033562
	officeLng := 106.949204
	// officeLat := -6.926958
	// officeLng := 106.908998
	distance := haversineDistance(officeLat, officeLng, lat, lng)
	if distance > 100 {
		return nil, utils.NewAppError(http.StatusForbidden, "Jarak absen keluar berada di luar area kantor (> 100 meter)")
	}

	attendance.ClockOut = &now
	attendance.ClockOutLat = &lat
	attendance.ClockOutLng = &lng
	attendance.Status = constants.AttendanceStatusPresent

	if err := q.Attendance.WithContext(context.Background()).Save(attendance); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat absen keluar")
	}

	return attendance, nil
}

func RequestIzin(userID float64, notes string) (*models.Attendance, *utils.AppError) {
	now := time.Now().In(locWIB)
	dateStr := now.Format("2006-01-02")

	q := query.Use(config.DB)
	existing, err := q.Attendance.WithContext(context.Background()).
		Where(q.Attendance.UserID.Eq(int64(userID)), q.Attendance.Date.Eq(dateStr)).First()

	uid := int64(userID)

	if err == nil {
		// Mid-day izin (Sudah absen masuk)
		if existing.Status != constants.AttendanceStatusProcess {
			return nil, utils.NewAppError(http.StatusConflict, "Status absen tidak valid untuk mengajukan izin (sudah selesai atau libur)")
		}

		time1200 := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, locWIB)
		if now.Before(time1200) {
			return nil, utils.NewAppError(http.StatusForbidden, "Izin setengah hari (Halfday) hanya dapat diajukan setelah batas jam 12:00 siang.")
		}

		existing.Status = constants.AttendanceStatusLeave
		existing.ClockOut = &now
		if existing.Notes == nil || *existing.Notes == "" {
			existing.Notes = &notes
		} else {
			updatedNotes := *existing.Notes + " | Izin: " + notes
			existing.Notes = &updatedNotes
		}

		if err := q.Attendance.WithContext(context.Background()).Save(existing); err != nil {
			return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengupdate status menjadi izin")
		}
		return existing, nil
	} else {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa data absensi")
		}
		// Izin sebelum absen masuk (Harus sebelum 12:00)
		time1200 := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, locWIB)
		if now.After(time1200) {
			return nil, utils.NewAppError(http.StatusForbidden, "Batas waktu pengajuan izin full-day (12:00) telah lewat. Jika sudah masuk, pastikan absen masuk terlebih dahulu.")
		}

		attendance := models.Attendance{
			UserID: &uid,
			Date:   dateStr,
			Status: constants.AttendanceStatusLeave,
			Notes:  &notes,
		}

		if err := q.Attendance.WithContext(context.Background()).Create(&attendance); err != nil {
			return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengajukan izin")
		}
		return &attendance, nil
	}
}

func GetTodayAttendance(userID float64) (*models.Attendance, *utils.AppError) {
	dateStr := time.Now().In(locWIB).Format("2006-01-02")
	q := query.Use(config.DB)
	attendance, err := q.Attendance.WithContext(context.Background()).
		Where(q.Attendance.UserID.Eq(int64(userID)), q.Attendance.Date.Eq(dateStr)).First()
	if err != nil {
		return nil, nil // Belum absen, tidak error tapi kosong
	}
	return attendance, nil
}

func GetAttendanceHistory(userID float64) ([]models.Attendance, *utils.AppError) {
	q := query.Use(config.DB)
	history, err := q.Attendance.WithContext(context.Background()).
		Where(q.Attendance.UserID.Eq(int64(userID))).Order(q.Attendance.Date.Desc()).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil riwayat absen")
	}
	result := make([]models.Attendance, 0, len(history))
	for _, attendance := range history {
		result = append(result, *attendance)
	}
	return result, nil
}

func GetAllAttendance() ([]modules.Attendance, *utils.AppError) {
	q := query.Use(config.DB)
	users, err := q.User.WithContext(context.Background()).Where(q.User.Role.Eq(string(constants.RoleEmployee))).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data absen")
	}
	userIDs := make([]int64, 0, len(users))
	usersByID := make(map[int64]*models.User, len(users))
	for _, user := range users {
		userIDs = append(userIDs, user.ID)
		usersByID[user.ID] = user
	}
	if len(userIDs) == 0 {
		return []modules.Attendance{}, nil
	}

	attendances, err := q.Attendance.WithContext(context.Background()).
		Where(q.Attendance.UserID.In(userIDs...)).Order(q.Attendance.Date.Desc()).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data absen")
	}
	result := make([]modules.Attendance, 0, len(attendances))
	for _, attendance := range attendances {
		var user *models.User
		if attendance.UserID != nil {
			user = usersByID[*attendance.UserID]
		}
		result = append(result, modules.Attendance{Attendance: *attendance, User: user})
	}
	return result, nil
}

type CreateManualAttendanceInput struct {
	UserID   uint    `json:"user_id" binding:"required"`
	Date     string  `json:"date" binding:"required"`
	ClockIn  *string `json:"clock_in"`
	ClockOut *string `json:"clock_out"`
	Grade    *string `json:"grade"`
	Status   *string `json:"status"`
	Notes    *string `json:"notes"`
}

func CreateManualAttendance(input CreateManualAttendanceInput) (*modules.Attendance, *utils.AppError) {
	dateValue := strings.TrimSpace(input.Date)
	attendanceDate, err := time.ParseInLocation("2006-01-02", dateValue, locWIB)
	if err != nil || attendanceDate.Format("2006-01-02") != dateValue {
		return nil, utils.NewAppError(http.StatusBadRequest, "Format tanggal tidak valid (gunakan YYYY-MM-DD)")
	}

	now := time.Now().In(locWIB)
	if attendanceDate.After(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, locWIB)) {
		return nil, utils.NewAppError(http.StatusBadRequest, "Tanggal absensi manual tidak boleh di masa depan")
	}

	q := query.Use(config.DB)
	employee, err := q.User.WithContext(context.Background()).
		Where(q.User.ID.Eq(databaseIDFromUint(input.UserID)), q.User.Role.Eq(string(constants.RoleEmployee))).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.NewAppError(http.StatusNotFound, "Karyawan tidak ditemukan")
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa data karyawan")
	}

	existingCount, err := q.Attendance.WithContext(context.Background()).
		Where(q.Attendance.UserID.Eq(databaseIDFromUint(input.UserID)), q.Attendance.Date.Eq(dateValue)).Count()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa data absensi")
	}
	if existingCount > 0 {
		return nil, utils.NewAppError(http.StatusConflict, "Absensi karyawan pada tanggal tersebut sudah ada")
	}

	clockIn, appErr := parseManualAttendanceTime(input.ClockIn, attendanceDate)
	if appErr != nil {
		return nil, appErr
	}
	clockOut, appErr := parseManualAttendanceTime(input.ClockOut, attendanceDate)
	if appErr != nil {
		return nil, appErr
	}
	if clockOut != nil && clockIn == nil {
		return nil, utils.NewAppError(http.StatusBadRequest, "Jam keluar tidak bisa diisi tanpa jam masuk")
	}
	if clockIn != nil && clockOut != nil && !clockOut.After(*clockIn) {
		return nil, utils.NewAppError(http.StatusBadRequest, "Jam keluar harus setelah jam masuk")
	}

	status := constants.AttendanceStatusProcess
	if input.Status != nil && strings.TrimSpace(string(*input.Status)) != "" {
		status = strings.TrimSpace(*input.Status)
	} else if clockIn != nil && clockOut != nil {
		status = constants.AttendanceStatusPresent
	} else if clockIn == nil {
		return nil, utils.NewAppError(http.StatusBadRequest, "Status wajib diisi jika jam masuk tidak tersedia")
	}

	switch status {
	case constants.AttendanceStatusPresent:
		if clockIn == nil || clockOut == nil {
			return nil, utils.NewAppError(http.StatusBadRequest, "Status Hadir memerlukan jam masuk dan jam keluar")
		}
	case constants.AttendanceStatusProcess:
		if clockIn == nil || clockOut != nil {
			return nil, utils.NewAppError(http.StatusBadRequest, "Status Proses memerlukan jam masuk tanpa jam keluar")
		}
	case constants.AttendanceStatusLeave:
		// Izin dapat dicatat tanpa jam, atau sebagai izin setengah hari dengan jam.
	default:
		return nil, utils.NewAppError(http.StatusBadRequest, "Status absensi harus Hadir, Proses, atau Izin")
	}

	grade := ""
	if clockIn != nil {
		grade = attendanceGrade(*clockIn)
	}
	if input.Grade != nil && strings.TrimSpace(*input.Grade) != "" {
		grade = strings.TrimSpace(*input.Grade)
	}

	userID := databaseIDFromUint(input.UserID)
	var gradeValue *string
	if grade != "" {
		gradeValue = &grade
	}
	attendance := &models.Attendance{
		UserID:   &userID,
		Date:     dateValue,
		ClockIn:  clockIn,
		ClockOut: clockOut,
		Grade:    gradeValue,
		Status:   status,
		Notes:    input.Notes,
	}
	if err := q.Attendance.WithContext(context.Background()).Create(attendance); err != nil {
		errLower := strings.ToLower(err.Error())
		if strings.Contains(errLower, "duplicate") || strings.Contains(errLower, "unique") {
			return nil, utils.NewAppError(http.StatusConflict, "Absensi karyawan pada tanggal tersebut sudah ada")
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat absensi manual")
	}

	return &modules.Attendance{Attendance: *attendance, User: employee}, nil
}

func parseManualAttendanceTime(value *string, attendanceDate time.Time) (*time.Time, *utils.AppError) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}

	clockValue := strings.TrimSpace(*value)
	var parsed time.Time
	var err error
	for _, layout := range []string{"15:04", "15:04:05"} {
		parsed, err = time.ParseInLocation(layout, clockValue, locWIB)
		if err == nil {
			value := time.Date(attendanceDate.Year(), attendanceDate.Month(), attendanceDate.Day(), parsed.Hour(), parsed.Minute(), parsed.Second(), 0, locWIB)
			if value.After(time.Now().In(locWIB)) {
				return nil, utils.NewAppError(http.StatusBadRequest, "Jam absensi tidak boleh di masa depan")
			}
			return &value, nil
		}
	}

	return nil, utils.NewAppError(http.StatusBadRequest, "Format jam tidak valid (gunakan HH:mm atau HH:mm:ss)")
}

func attendanceGrade(clockIn time.Time) string {
	clockIn = clockIn.In(locWIB)
	time750 := time.Date(clockIn.Year(), clockIn.Month(), clockIn.Day(), 7, 50, 0, 0, locWIB)
	time800 := time.Date(clockIn.Year(), clockIn.Month(), clockIn.Day(), 8, 0, 0, 0, locWIB)
	time810 := time.Date(clockIn.Year(), clockIn.Month(), clockIn.Day(), 8, 10, 0, 0, locWIB)

	if clockIn.Before(time750) || clockIn.Equal(time750) {
		return "Disiplin"
	}
	if (clockIn.After(time750) && clockIn.Before(time800)) || clockIn.Equal(time800) {
		return "Tepat Waktu"
	}
	if (clockIn.After(time800) && clockIn.Before(time810)) || clockIn.Equal(time810) {
		return "Toleransi Terlambat"
	}
	return "Terlambat"
}

type UpdateAttendanceInput struct {
	ClockIn  *string `json:"clock_in"`
	ClockOut *string `json:"clock_out"`
	Grade    *string `json:"grade"`
	Status   *string `json:"status"`
	Notes    *string `json:"notes"`
}

func UpdateAttendance(id string, input UpdateAttendanceInput) (*modules.Attendance, *utils.AppError) {
	attendanceID, err := parseDatabaseID(id)
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Data absensi tidak ditemukan")
	}
	q := query.Use(config.DB)
	attendance, err := q.Attendance.WithContext(context.Background()).Where(q.Attendance.ID.Eq(attendanceID)).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Data absensi tidak ditemukan")
	}

	attendanceDate, err := time.ParseInLocation("2006-01-02", attendance.Date, locWIB)
	if err != nil {
		attendanceDate = time.Now().In(locWIB)
	}

	// Update ClockIn
	if input.ClockIn != nil {
		str := strings.TrimSpace(*input.ClockIn)
		if str == "" {
			attendance.ClockIn = nil
		} else {
			if t, err := time.ParseInLocation("15:04", str, locWIB); err == nil {
				parsed := time.Date(attendanceDate.Year(), attendanceDate.Month(), attendanceDate.Day(), t.Hour(), t.Minute(), 0, 0, locWIB)
				attendance.ClockIn = &parsed
			} else if t, err := time.ParseInLocation("15:04:05", str, locWIB); err == nil {
				parsed := time.Date(attendanceDate.Year(), attendanceDate.Month(), attendanceDate.Day(), t.Hour(), t.Minute(), t.Second(), 0, locWIB)
				attendance.ClockIn = &parsed
			} else if t, err := time.Parse(time.RFC3339, str); err == nil {
				tInLoc := t.In(locWIB)
				attendance.ClockIn = &tInLoc
			} else {
				return nil, utils.NewAppError(http.StatusBadRequest, "Format jam masuk tidak valid (gunakan format HH:mm)")
			}
		}
	}

	// Update ClockOut
	if input.ClockOut != nil {
		str := strings.TrimSpace(*input.ClockOut)
		if str == "" {
			attendance.ClockOut = nil
		} else {
			if t, err := time.ParseInLocation("15:04", str, locWIB); err == nil {
				parsed := time.Date(attendanceDate.Year(), attendanceDate.Month(), attendanceDate.Day(), t.Hour(), t.Minute(), 0, 0, locWIB)
				attendance.ClockOut = &parsed
			} else if t, err := time.ParseInLocation("15:04:05", str, locWIB); err == nil {
				parsed := time.Date(attendanceDate.Year(), attendanceDate.Month(), attendanceDate.Day(), t.Hour(), t.Minute(), t.Second(), 0, locWIB)
				attendance.ClockOut = &parsed
			} else if t, err := time.Parse(time.RFC3339, str); err == nil {
				tInLoc := t.In(locWIB)
				attendance.ClockOut = &tInLoc
			} else {
				return nil, utils.NewAppError(http.StatusBadRequest, "Format jam keluar tidak valid (gunakan format HH:mm)")
			}
		}
	}

	// Update Grade
	if input.Grade != nil && strings.TrimSpace(*input.Grade) != "" {
		grade := strings.TrimSpace(*input.Grade)
		attendance.Grade = &grade
	} else if attendance.ClockIn != nil {
		cIn := *attendance.ClockIn
		time750 := time.Date(cIn.Year(), cIn.Month(), cIn.Day(), 7, 50, 0, 0, locWIB)
		time800 := time.Date(cIn.Year(), cIn.Month(), cIn.Day(), 8, 0, 0, 0, locWIB)
		time810 := time.Date(cIn.Year(), cIn.Month(), cIn.Day(), 8, 10, 0, 0, locWIB)

		if cIn.Before(time750) || cIn.Equal(time750) {
			grade := "Disiplin"
			attendance.Grade = &grade
		} else if (cIn.After(time750) && cIn.Before(time800)) || cIn.Equal(time800) {
			grade := "Tepat Waktu"
			attendance.Grade = &grade
		} else if (cIn.After(time800) && cIn.Before(time810)) || cIn.Equal(time810) {
			grade := "Toleransi Terlambat"
			attendance.Grade = &grade
		} else {
			grade := "Terlambat"
			attendance.Grade = &grade
		}
	}

	// Update Status
	if input.Status != nil && strings.TrimSpace(*input.Status) != "" {
		attendance.Status = strings.TrimSpace(*input.Status)
	} else {
		if attendance.ClockIn != nil && attendance.ClockOut != nil {
			attendance.Status = constants.AttendanceStatusPresent
		} else if attendance.ClockIn != nil && attendance.ClockOut == nil {
			attendance.Status = constants.AttendanceStatusProcess
		}
	}

	// Update Notes
	if input.Notes != nil {
		attendance.Notes = input.Notes
	}

	if err := q.Attendance.WithContext(context.Background()).Save(attendance); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui data absensi")
	}

	response := &modules.Attendance{Attendance: *attendance}
	if attendance.UserID != nil {
		user, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(*attendance.UserID)).First()
		if err == nil {
			response.User = user
		}
	}
	return response, nil
}
