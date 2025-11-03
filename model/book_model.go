package model

import (
	"context"
	"database/sql"
	"time"
)

type Book struct {
	Id        int64     `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
}

type BookModel interface {
	Create(book *Book) (int64, error)
	FindAll() ([]Book, error)
	FindById(id int64) (Book, error)
	Update(id int64, book *Book) error
	Delete(id int64) error
}

type bookModel struct {
	DB *sql.DB
}

func NewBookModel(db *sql.DB) BookModel {
	return &bookModel{DB: db}
}

func (m *bookModel) Create(book *Book) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `INSERT INTO books (author, title, created_at) VALUES (?, ?, ?)`
	res, err := m.DB.ExecContext(ctx, query, &book.Author, &book.Title, time.Now())
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (m *bookModel) FindAll() ([]Book, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "SELECT id, author, title, created_at FROM books ORDER BY id DESC"
	rows, err := m.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.Id, &b.Author, &b.Title, &b.CreatedAt); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, nil
}

func (m *bookModel) FindById(id int64) (Book, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "SELECT id, author, title, created_at FROM books WHERE id = ?"
	row := m.DB.QueryRowContext(ctx, query, id)
	var book Book
	err := row.Scan(&book.Id, &book.Author, &book.Title, &book.CreatedAt)
	if err != nil {
		return Book{}, err
	}

	return book, nil
}

func (m *bookModel) Update(id int64, bookData *Book) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "UPDATE books SET author = ?, title = ? WHERE id = ?"
	_, err := m.DB.ExecContext(ctx, query, bookData.Author, bookData.Title, id)
	if err != nil {
		return err
	}
	return nil
}

func (m *bookModel) Delete(id int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := "DELETE books WHERE id = ?"
	_, err := m.DB.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	return nil
}
