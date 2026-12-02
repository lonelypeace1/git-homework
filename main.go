package main

import (
	"context"
	"fmt"
	"study/feature_postgres/simple_connection"
	"study/feature_postgres/simple_sql"
)

func main() {
	ctx := context.Background()

	conn, err := simple_connection.CreateConnection(ctx)
	if err != nil {
		panic(err)
	}

	if err := simple_sql.CreateTable(ctx, conn); err != nil {
		panic(err)
	}

	// reviewOruell := "Крутая антиутопия"
	// reviewTolstoy := "Очень большая.."
	// reviewKuprin := "Прекрасная, навевает воспоминаний"

	// booksToAdd := []simple_sql.Book{
	// 	{
	// 		Title: "1984",
	// 		Author: "Джордж Оруэлл",
	// 		Review: &reviewOruell,
	// 		DataRelease: 1949,
	// 		IsRead: false,
	// 		BookStart: time.Now(),
	// 		BookFinish: nil,
	// 	},
	// 	{
	// 		Title: "Мастер и маргарита",
	// 		Author: "Михаил Булгаков",
	// 		Review: nil,
	// 		DataRelease: 1967,
	// 		IsRead: false,
	// 		BookStart: time.Now(),
	// 		BookFinish: nil,
	// 	},
	// 	{
	// 		Title: "Война и мир",
	// 		Author: "Лев Толстой",
	// 		Review: &reviewTolstoy,
	// 		DataRelease: 1867,
	// 		IsRead: false,
	// 		BookStart: time.Now(),
	// 		BookFinish: nil,
	// 	},
	// }

	// for _, book := range booksToAdd {
	// 	if err := simple_sql.AddBook(ctx, conn, book); err != nil {
	// 		panic(err)
	// 	}
	// }

	// books, err2 := simple_sql.AllRows(ctx, conn)
	// if err2 != nil {
	// 	panic(err2)
	// }

	// for _, book := range books {
	// 	if book.ID == 3 {
	// 		book.Title = "Гранатовый браслет"
	// 		book.Author = "Александр Куприн"
	// 		book.Review = &reviewKuprin
	// 		book.DataRelease = 1911
	// 		book.IsRead = true
	// 		now := time.Now()
	// 		book.BookFinish = &now

	// 		if err := simple_sql.UpdateBook(ctx, conn, book); err != nil {
	// 			panic(err)
	// 		}

	// 		break
	// 	}
	// }

	// pp.Println(books)

	// if err := simple_sql.DeleteRows(ctx, conn, []int{1,3}); err != nil {
	// 	panic(err)
	// }

	// UpdatedBooks, err2 := simple_sql.AllRows(ctx, conn)
	// if err2 != nil {
	// 	panic(err2)
	// }

	// pp.Println(UpdatedBooks)

	// for i := 1; i <= 30; i++ {
	// 	bk := simple_sql.Book{
	// 		Title: fmt.Sprintf("Книга номер %d", i),
	// 	}
	// 	simple_sql.AddBook(ctx, conn, bk)
	// }


	simple_sql.ListPages(ctx, conn, 4)

	fmt.Println("успешно")
}
