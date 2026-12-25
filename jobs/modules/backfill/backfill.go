package backfillJobsModules

import (
	"context"
	"log"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/query"
)

var Backfill = &backfill{}

type backfill struct{}

func (j *backfill) Run() {
	q := query.Use(config.DB)
	ctx := context.Background()

	admin, err := q.User.WithContext(ctx).
		Where(q.User.Role.Eq(string(constants.RoleAdmin))).
		First()
	if err != nil {
		log.Println("Tidak menemukan admin, melewati backfill")
		return
	}

	result, err := q.User.WithContext(ctx).
		Where(
			q.User.Role.Eq(string(constants.RoleCustomer)),
			q.User.RegisteredByID.IsNull(),
		).
		UpdateSimple(q.User.RegisteredByID.Value(admin.ID))

	if err != nil {
		log.Println("Error backfilling registered_by_id:", err)
	} else if result.RowsAffected > 0 {
		log.Printf("Berhasil mengisi registered_by_id untuk %d pelanggan\n", result.RowsAffected)
	}
}
