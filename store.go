package main

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type Store struct {
	db *sqlx.DB
}

type Storage interface {
	CreateBook(*Book) error
	CreateHighlights([]Highlight) error
	GetBookByISBN(string) (*Book, error)
	GetRandomHighlights(limit, userId int) ([]Highlight, error)
	GetUserByID(uuid.UUID) (*User, error)
}

func NewStore(Storage *PGStorage) *Store {
	return &Store{db: Storage.db}
}

func (s *Store) CreateBook(b *Book) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO books (isbn, title, authors)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	err = tx.QueryRow(
		query,
		b.ISBN,
		b.Title,
		b.Authors,
	).Scan(&b.ID, &b.CreatedAt)

	if err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) CreateHighlights(hs []Highlight) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for i, h := range hs {
		_, err := tx.Exec(
			"INSERT INTO highlights (text, location, note, user_id, book_id) VALUES ($1, $2, $3, $4, $5)",
			h.Text, h.Location, h.Note, h.UserID, h.BookID,
		)
		if err != nil {
			return fmt.Errorf("failed to insert highlight index=%d book_id=%s user_id=%s: %w", i, h.BookID.String(), h.UserID.String(), err)
		}
	}

	return tx.Commit()
}

func (s *Store) GetBookByISBN(isbn string) (*Book, error) {
	var book Book

	query := `
		SELECT id, isbn, title, authors, created_at
		FROM books
		WHERE isbn = $1
	`

	err := s.db.Get(&book, query, isbn)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("book not found")
		}
		return nil, err
	}

	return &book, nil
}

func (s *Store) GetRandomHighlights(n, userID int) ([]Highlight, error) {
	var highlights []Highlight

	query := `
		SELECT id, text, location, note, user_id, book_id, created_at
		FROM highlights
		WHERE user_id = $1
		ORDER BY RANDOM()
		LIMIT $2
	`

	err := s.db.Select(&highlights, query, userID, n)
	if err != nil {
		return nil, err
	}

	return highlights, nil
}

func (s *Store) GetUserByID(id uuid.UUID) (*User, error) {
	var u User

	query := `SELECT id, email, first_name, last_name, created_at FROM users WHERE id = $1`
	err := s.db.Get(&u, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	return &u, nil
}
