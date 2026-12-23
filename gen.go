//go:build ignore

package main

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gen"
	"gorm.io/gorm"
)

var supportedTables = []string{
	"users",
	"device_lockouts",
	"attendances",
	"wifi_packages",
	"payments",
	"payment_submissions",
	"overtimes",
	"subscriptions",
	"allowances",
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "GORM Gen:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	dsn := strings.TrimSpace(os.Getenv("GORM_GEN_DSN"))
	if dsn == "" {
		return errors.New("GORM_GEN_DSN wajib diisi dengan DSN PostgreSQL lokal")
	}
	if !isLocalDSN(dsn) && os.Getenv("GORM_GEN_ALLOW_REMOTE") != "true" {
		return errors.New("DSN bukan localhost; set GORM_GEN_ALLOW_REMOTE=true hanya jika memang ingin membaca schema database remote")
	}

	tables, err := selectTables(args)
	if err != nil {
		return err
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("gagal membuka koneksi PostgreSQL: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("gagal mengambil koneksi SQL: %w", err)
	}
	defer sqlDB.Close()

	g := gen.NewGenerator(gen.Config{
		OutPath:           filepath.Join("database", "query"),
		ModelPkgPath:      filepath.Join("database", "models", "generated"),
		Mode:              gen.WithDefaultQuery | gen.WithQueryInterface,
		FieldNullable:     true,
		FieldWithIndexTag: true,
		FieldWithTypeTag:  true,
	})
	g.UseDB(db)

	for _, table := range tables {
		g.GenerateModel(table)
	}
	g.Execute()
	return nil
}

func selectTables(args []string) ([]string, error) {
	if len(args) == 0 {
		return supportedTables, nil
	}

	allowed := make(map[string]struct{}, len(supportedTables))
	for _, table := range supportedTables {
		allowed[table] = struct{}{}
	}

	selected := make([]string, 0, len(args))
	for _, table := range args {
		if _, ok := allowed[table]; !ok {
			return nil, fmt.Errorf("table %q tidak termasuk model aplikasi yang didukung", table)
		}
		selected = append(selected, table)
	}
	return selected, nil
}

var hostPattern = regexp.MustCompile(`(?:^|\s)host=([^\s]+)`)

func isLocalDSN(dsn string) bool {
	var host string
	if strings.Contains(dsn, "://") {
		parsed, err := url.Parse(dsn)
		if err != nil {
			return false
		}
		host = parsed.Hostname()
	} else if match := hostPattern.FindStringSubmatch(dsn); len(match) == 2 {
		host = strings.Trim(match[1], `"'`)
	}

	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
