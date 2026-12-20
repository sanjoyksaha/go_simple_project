package database

import (
	"context"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

func Connect(dsn string) (*sqlx.DB, error) {
	//dns := fmt.Sprintf("root:''@tcp(localhost:3306)/test_db?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci@loc=UTC+6@clientFoundRows=True")
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Verify database connectivity.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()

		return nil, fmt.Errorf(
			"mysql ping failed: %w",
			err,
		)
	}

	return db, nil
}
