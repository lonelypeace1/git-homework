package simple_sql

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func GetBooksPage(ctx context.Context, conn *pgx.Conn, limit int, offset int) ([]Book, error) {
	sqlQuery := `
	SELECT id, title, author, review, data_release, is_read, book_start, book_finish
	FROM books
	ORDER BY id ASC
	LIMIT $1 OFFSET $2;
	`

	rows, err := conn.Query(ctx, sqlQuery, limit, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	books := make([]Book, 0)

	for rows.Next() {
		var book Book
		if err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.Review, &book.DataRelease, &book.IsRead, &book.BookStart, &book.BookFinish); err != nil {
			return nil, err
		}

		books = append(books, book)
	}

	return books, nil
}

func ListPages(ctx context.Context, conn *pgx.Conn, N int) {
	page := 1
	offset := 0

	for {
		books, err := GetBooksPage(ctx, conn, N, offset)
		if err != nil {
			panic(err)
		}

		if len(books) == 0 {
			break
		}

		fmt.Printf("Страница %d: %v\n", page, books)

		page++
		offset += N
	}
}
