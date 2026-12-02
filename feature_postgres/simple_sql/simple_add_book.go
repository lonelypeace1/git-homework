package simple_sql

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func AddBook(ctx context.Context, conn *pgx.Conn, bk Book) error {
	sqlQuery := `
	INSERT INTO books (title, author, review, data_release, is_read, book_start, book_finish)
	VALUES ($1, $2, $3, $4, $5, $6, $7);
	`

	_, err := conn.Exec(ctx, sqlQuery, bk.Title, bk.Author, bk.Review, bk.DataRelease, bk.IsRead, bk.BookStart, bk.BookFinish)

	return err
}
