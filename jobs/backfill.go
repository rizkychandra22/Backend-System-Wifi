package jobs

import (
	"context"
	"log"

	"app-netverse/config"
	"app-netverse/database"
	"app-netverse/database/gen/query"
)

func BackfillRegisteredBy() {
	q := query.Use(config.DB)
	ctx := context.Background()

	admin, err := q.User.WithContext(ctx).
		Where(q.User.Role.Eq(string(database.RoleAdmin))).
		First()
	if err != nil {
		log.Println("Tidak menemukan admin, melewati backfill")
		return
	}

	result, err := q.User.WithContext(ctx).
		Where(
			q.User.Role.Eq(string(database.RoleCustomer)),
			q.User.RegisteredByID.IsNull(),
		).
		UpdateSimple(q.User.RegisteredByID.Value(admin.ID))

	if err != nil {
		log.Println("Error backfilling registered_by_id:", err)
	} else if result.RowsAffected > 0 {
		log.Printf("Berhasil mengisi registered_by_id untuk %d pelanggan\n", result.RowsAffected)
	}
}
