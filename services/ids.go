package services

import "strconv"

func parseDatabaseID(raw string) (int64, error) {
	return strconv.ParseInt(raw, 10, 64)
}

func databaseIDFromUint(id uint) int64 {
	return int64(id)
}

func databaseIDPointerFromUint(id *uint) *int64 {
	if id == nil {
		return nil
	}
	converted := int64(*id)
	return &converted
}
