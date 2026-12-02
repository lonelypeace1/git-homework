package simple_sql

import "time"

type Book struct {
	ID          int
	Title       string
	Author      string
	Review      *string
	DataRelease int
	IsRead      bool
	BookStart   time.Time
	BookFinish  *time.Time
}
