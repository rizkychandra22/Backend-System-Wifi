package packageWifiHandlersModules

import (
	"app-netverse/dto"
	"app-netverse/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

var PackageWifiHandler = &packageWifiHandlers{}

type packageWifiHandlers struct{}

func (h *packageWifiHandlers) CreateWifiPackage(c *gin.Context) {
	var input dto.WifiPackageCreateRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ws, appErr := services.CreateWifiPackage(input.Name, input.Price)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Layanan WiFi berhasil dibuat", "data": ws})
}

func (h *packageWifiHandlers) GetWifiPackages(c *gin.Context) {
	ws, appErr := services.GetWifiPackages()
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": ws})
}

func (h *packageWifiHandlers) UpdateWifiPackage(c *gin.Context) {
	var input dto.WifiPackageUpdateRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ws, appErr := services.UpdateWifiPackage(c.Param("id"), input.Name, input.Price)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Layanan WiFi berhasil diperbarui", "data": ws})
}

func (h *packageWifiHandlers) DeleteWifiPackage(c *gin.Context) {
	appErr := services.DeleteWifiPackage(c.Param("id"))
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Layanan WiFi berhasil dihapus"})
}
