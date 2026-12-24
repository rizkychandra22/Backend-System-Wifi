package customerHandlersModules

import (
	"app-netverse/constants"
	"app-netverse/services"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

var CustomerHandlers = &customerHandlers{}

type customerHandlers struct{}

func (h *customerHandlers) GetCustomerSubscription(c *gin.Context) {
	customerID := c.Param("id")

	userRoleClaim, exists := c.Get("userRole")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userRole := userRoleClaim.(string)

	if userRole == string(constants.RoleCustomer) {
		userIDClaim, _ := c.Get("userID")
		userID := uint(userIDClaim.(float64))

		if fmt.Sprintf("%d", userID) != customerID {
			c.JSON(http.StatusForbidden, gin.H{"error": "You can only view your own subscription"})
			return
		}
	}

	subscription, appErr := services.GetCustomerSubscription(customerID)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	if subscription == nil {
		c.JSON(http.StatusOK, gin.H{"data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": subscription})
}
