package routers

import (
	allowanceRoutersModules "app-netverse/routers/modules/allowance"
	attendanceRoutersModules "app-netverse/routers/modules/attendance"
	authRoutersModules "app-netverse/routers/modules/auth"
	overtimeRoutersModules "app-netverse/routers/modules/overtime"
	packageRoutersModules "app-netverse/routers/modules/package"
	paymentRoutersModules "app-netverse/routers/modules/payment"
	subscriptionRoutersModules "app-netverse/routers/modules/subscription"
	userRoutersModules "app-netverse/routers/modules/user"

	"github.com/gin-gonic/gin"
)

func SetupRouters(r *gin.Engine) {
	authRoutersModules.SetupAuthRoutes(r)
	userRoutersModules.SetupUserRoutes(r)
	attendanceRoutersModules.SetupAttendanceRoutes(r)
	packageRoutersModules.SetupPackageRoutes(r)
	paymentRoutersModules.SetupPaymentRoutes(r)
	overtimeRoutersModules.SetupOvertimeRoutes(r)
	subscriptionRoutersModules.SetupSubscriptionRoutes(r)
	allowanceRoutersModules.SetupAllowanceRoutes(r)
}
