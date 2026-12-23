package services

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"
)

var billingLocation = func() *time.Location {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return location
}()

func billingNow() time.Time {
	return time.Now().In(billingLocation)
}

func billingDate(value time.Time) time.Time {
	value = value.In(billingLocation)
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, billingLocation)
}

func nextBillingDate(from time.Time, billingDay int) time.Time {
	local := from.In(billingLocation)
	monthStart := time.Date(local.Year(), local.Month()+1, 1, 0, 0, 0, 0, billingLocation)
	lastDay := time.Date(monthStart.Year(), monthStart.Month()+1, 0, 0, 0, 0, 0, billingLocation).Day()
	if billingDay < 1 {
		billingDay = local.Day()
	}
	if billingDay > lastDay {
		billingDay = lastDay
	}
	return time.Date(monthStart.Year(), monthStart.Month(), billingDay, 0, 0, 0, 0, billingLocation)
}

func calculateBillAmounts(price float64) (packagePrice, ppn, totalAmount float64) {
	totalAmount = price
	ppn = totalAmount * 0.11
	packagePrice = totalAmount - ppn
	return packagePrice, ppn, totalAmount
}

func normalizeStaffPaymentMethod(method string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(method)) {
	case "cash":
		return "Cash", true
	case "bca":
		return "BCA", true
	case "dana":
		return "Dana", true
	case "qris":
		return "Qris", true
	default:
		return "", false
	}
}

func newInvoiceNumber() (string, error) {
	first, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		return "", err
	}
	second, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("INV-%04d-%04d", first.Int64(), second.Int64()), nil
}
