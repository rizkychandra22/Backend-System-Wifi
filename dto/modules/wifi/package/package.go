package packageWifiDtoModules

type WifiPackageCreateRequest struct {
	Name  string  `json:"name" binding:"required"`
	Price float64 `json:"price" binding:"required"`
}

type WifiPackageUpdateRequest struct {
	Name  *string  `json:"name"`
	Price *float64 `json:"price"`
}
