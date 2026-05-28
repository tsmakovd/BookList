package todo

import (
	"sync"
)

type List struct {
	books map[string]Book
	mtx   sync.RWMutex
}

func NewList() *List {
	return &List{
		books: make(map[string]Book),
	}
}

func (l *List) AddBook(book Book) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.books[book.Title]; ok {
		return ErrBookAlreadyExists
	}

	l.books[book.Title] = book

	return nil
}

func (l *List) DeleteBook(title string) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	_, ok := l.books[title]
	if !ok {
		return ErrBookNotFound
	}
	delete(l.books, title)

	return nil
}

func (l *List) CompleteBook(title string) (Book, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	book, ok := l.books[title]
	if !ok {
		return Book{}, ErrBookNotFound
	}

	book.Complete()

	l.books[title] = book

	return l.books[title], nil
}

func (l *List) UnCompleteBook(title string) error {
	book, ok := l.books[title]
	if !ok {
		return ErrBookNotFound
	}

	book.Uncomplete()

	l.books[title] = book

	return nil
}

func (l *List) GetBook(title string) (Book, error) {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	book, ok := l.books[title]
	if !ok {
		return Book{}, ErrBookNotFound
	}

	return book, nil
}

func (l *List) ListBooks() map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	tmp := make(map[string]Book)
	for k, v := range l.books {
		tmp[k] = v
	}

	return tmp
}

func (l *List) ListCompletedOrUncompletedBooks(read bool) map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	result := make(map[string]Book)

	for title, book := range l.books {
		if book.Read == read {
			result[title] = book
		}

	}

	return result
}

func (l *List) ListBooksByAuthor(author string) map[string]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	booksByAuthor := make(map[string]Book)

	for title, book := range l.books {
		if book.Author == author {
			booksByAuthor[title] = book
		}
	}

	return booksByAuthor
}
