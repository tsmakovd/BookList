package todo

import "time"

type Book struct {
	Title   string
	Author  string
	Pages   int
	Read    bool
	AddedAt time.Time
	ReadAt  *time.Time
}

func NewBook(title string, author string, pages int) Book {
	return Book{
		Title:  title,
		Author: author,
		Pages:  pages,

		Read:    false,
		AddedAt: time.Now(),
		ReadAt:  nil,
	}
}

func (b *Book) Complete() {
	b.Read = true

	now := time.Now()
	b.ReadAt = &now
}

func (b *Book) Uncomplete() {
	b.Read = false
	b.ReadAt = nil
}
