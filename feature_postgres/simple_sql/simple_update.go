package simple_sql

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func UpdateBook(ctx context.Context, conn *pgx.Conn, book Book) error {
	sqlQuery := `
	UPDATE books
	SET title=$1, author=$2, review=$3, data_release=$4, is_read=$5, book_start=$6, book_finish=$7
	WHERE id=$8;
	`

	_, err := conn.Exec(ctx, sqlQuery, book.Title, book.Author, book.Review, book.DataRelease, book.IsRead, book.BookStart, book.BookFinish, book.ID)

	return err
}
