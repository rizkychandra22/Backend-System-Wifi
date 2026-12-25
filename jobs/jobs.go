package jobs

import (
	attendanceSchedulerJobsModules "app-netverse/jobs/modules/attendanceScheduler"
	autoCheckoutJobsModules "app-netverse/jobs/modules/autoCheckout"
	backfillJobsModules "app-netverse/jobs/modules/backfill"
	holidayJobsModules "app-netverse/jobs/modules/holiday"
)

var AttendanceScheduler = attendanceSchedulerJobsModules.AttendanceScheduler
var AutoCheckout = autoCheckoutJobsModules.AutoCheckout
var Backfill = backfillJobsModules.Backfill
var Holiday = holidayJobsModules.Holiday

var AutoRunning = []interface{}{AttendanceScheduler, Backfill}

func InitializeJobs() {
	for _, job := range AutoRunning {
		if scheduler, ok := job.(interface{ Start() }); ok {
			scheduler.Start()
		}
	}
}
