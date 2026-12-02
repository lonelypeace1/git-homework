package simple_sql

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func CreateTable(ctx context.Context, conn *pgx.Conn) error {
	sqlQuery := `
	CREATE TABLE IF NOT EXISTS books (
		id SERIAL PRIMARY KEY,
		title VARCHAR(300) NOT NULL,
		author VARCHAR(100) NOT NULL,
	    review VARCHAR,
		data_release int NOT NULL,
		is_read BOOLEAN NOT NULL,
		book_start TIMESTAMP NOT NULL,
		book_finish TIMESTAMP
	);
	`

	_, err := conn.Exec(ctx, sqlQuery)

	return err
}

