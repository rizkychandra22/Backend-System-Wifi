package packageServicesModules

import (
	"app-netverse/config"
	"app-netverse/database"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/utils"
	"context"
	"net/http"
)

func CreateWifiPackage(name string, price float64) (*models.WifiPackage, *utils.AppError) {
	ws := &models.WifiPackage{Name: name, Price: price}
	if err := query.Use(config.DB).WifiPackage.WithContext(context.Background()).Create(ws); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal membuat layanan WiFi")
	}
	return ws, nil
}

func GetWifiPackages() ([]models.WifiPackage, *utils.AppError) {
	packages, err := query.Use(config.DB).WifiPackage.WithContext(context.Background()).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data layanan WiFi")
	}

	result := make([]models.WifiPackage, 0, len(packages))
	for _, packageModel := range packages {
		result = append(result, *packageModel)
	}
	return result, nil
}

func UpdateWifiPackage(id string, name *string, price *float64) (*models.WifiPackage, *utils.AppError) {
	packageID, err := database.ParseID(id)
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Layanan WiFi tidak ditemukan")
	}
	q := query.Use(config.DB)
	ws, err := q.WifiPackage.WithContext(context.Background()).Where(q.WifiPackage.ID.Eq(packageID)).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Layanan WiFi tidak ditemukan")
	}

	if name != nil {
		ws.Name = *name
	}
	if price != nil {
		ws.Price = *price
	}
	if err := q.WifiPackage.WithContext(context.Background()).Save(ws); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui layanan WiFi")
	}
	return ws, nil
}

func DeleteWifiPackage(id string) *utils.AppError {
	packageID, err := database.ParseID(id)
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Layanan WiFi tidak ditemukan")
	}
	q := query.Use(config.DB)
	ws, err := q.WifiPackage.WithContext(context.Background()).Where(q.WifiPackage.ID.Eq(packageID)).First()
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Layanan WiFi tidak ditemukan")
	}
	if _, err := q.WifiPackage.WithContext(context.Background()).Delete(ws); err != nil {
		return utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus layanan WiFi")
	}
	return nil
}
