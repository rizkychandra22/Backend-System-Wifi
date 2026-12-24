//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"app-netverse/config"

	"gorm.io/gen"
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
	appConfig, err := config.LoadAppConfig()
	if err != nil {
		return err
	}
	if !appConfig.Database.IsLocal() && os.Getenv("GORM_GEN_ALLOW_REMOTE") != "true" {
		return fmt.Errorf("database %q bukan localhost; set GORM_GEN_ALLOW_REMOTE=true hanya jika memang ingin membaca schema database remote", appConfig.Database.Host)
	}

	tables, err := selectTables(args)
	if err != nil {
		return err
	}

	db, err := config.ConnectDatabase(appConfig.Database)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("gagal mengambil koneksi SQL: %w", err)
	}
	defer sqlDB.Close()

	g := gen.NewGenerator(gen.Config{
		OutPath:           filepath.Join("database", "gen", "query"),
		ModelPkgPath:      filepath.Join("database", "gen", "models"),
		Mode:              gen.WithDefaultQuery | gen.WithQueryInterface,
		FieldNullable:     true,
		FieldWithIndexTag: true,
		FieldWithTypeTag:  true,
	})
	g.UseDB(db)

	generatedModels := make([]interface{}, 0, len(tables))
	for _, table := range tables {
		generatedModels = append(generatedModels, g.GenerateModel(table))
	}
	g.ApplyBasic(generatedModels...)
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
