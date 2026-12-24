package database

import "strconv"

func ParseID(raw string) (int64, error) {
	return strconv.ParseInt(raw, 10, 64)
}

func IDFromUint(id uint) int64 {
	return int64(id)
}

func IDPointerFromUint(id *uint) *int64 {
	if id == nil {
		return nil
	}
	converted := int64(*id)
	return &converted
}
