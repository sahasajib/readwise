package main

import (
	"time"

	"github.com/google/uuid"
)

type RawExtractBook struct {
	ASIN       string               `json:"asin"`
	Title      string               `json:"title"`
	Authors    string               `json:"authors"`
	Highlights []RawExtractHighlist `json:"highlights"`
}
type RawExtractHighlist struct {
	Text       string `json:"text"`
	IsNoteOnly bool   `json:"isNoteOnly"`
	Location   struct {
		Value int    `json:"value"`
		URL   string `json:"url"`
	} `json:"location"`
	Note string `json:"note"`
}


type Book struct {
	ID        uuid.UUID `db:"id" json:"id"`
	ISBN      string    `db:"isbn" json:"isbn"`
	Title     string    `db:"title" json:"title"`
	Authors   string    `db:"authors" json:"authors"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

type Highlight struct {
	ID        uuid.UUID `db:"id" json:"id"`
	Text      string    `db:"text" json:"text"`
	Location  string    `db:"location" json:"location"`
	Note      string    `db:"note" json:"note"`
	UserID    uuid.UUID `db:"user_id" json:"userId"`
	BookID    uuid.UUID `db:"book_id" json:"bookId"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

type User struct {
	ID        uuid.UUID `db:"id" json:"id"`
	Email     string    `db:"email" json:"email"`
	FirstName string    `db:"first_name" json:"firstName"`
	LastName  string    `db:"last_name" json:"lastName"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

