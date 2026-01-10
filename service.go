package main

import (
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type Service struct {
	store Storage
}

func NewService(store Storage) *Service {
	return &Service{store: store}
}

func (s *Service) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/users/{userID}/parse-kindle-file", s.handleParseKindleFile).Methods("POST")
}

func (s *Service) handleParseKindleFile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["userID"]

	file, _, err := r.FormFile("file")
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, fmt.Sprintf("Error parsing file: %v", err))
		return
	}

	defer file.Close()

	//parse that multipart file
	raw, err := parseKindleExtractFile(file)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, fmt.Sprintf("Error parsing file: %v", err))
		return
	}

	userIdInt, err := uuid.Parse(userID)
	if err != nil {
		WriteJSON(w, http.StatusBadRequest, fmt.Sprintf("invalid user id: %v", err))
		return
	}

	if err := s.createDataFromRawBook(raw, userIdInt); err != nil {
		log.Println("createDataFromRawBook error:", err)
		WriteJSON(w, http.StatusInternalServerError, fmt.Sprintf("Error create date from raw book: %v", err))
		return
	}
	WriteJSON(w, http.StatusOK, "Successfully parsed file")
}

func parseKindleExtractFile(file multipart.File) (*RawExtractBook, error) {
	decoder := json.NewDecoder(file)
	raw := new(RawExtractBook)
	if err := decoder.Decode(raw); err != nil {
		return nil, err
	}
	return raw, nil
}

func (s *Service) createDataFromRawBook(raw *RawExtractBook, userID uuid.UUID) error {
	// verify user exists
	if _, err := s.store.GetUserByID(userID); err != nil {
		return fmt.Errorf("user %s not found: %w", userID.String(), err)
	}
	book, err := s.store.GetBookByISBN(raw.ASIN)
	if err != nil {
		// Book not found → create
		book = &Book{
			ISBN:    raw.ASIN,
			Title:   raw.Title,
			Authors: raw.Authors,
		}
		if err := s.store.CreateBook(book); err != nil {
			return err
		}
	}

	// create highlights
	hs := make([]Highlight, len(raw.Highlights))
	for i, h := range raw.Highlights {
		hs[i] = Highlight{
			Text:     h.Text,
			Location: h.Location.URL,
			Note:     h.Note,
			UserID:   userID,
			BookID:   book.ID,
		}
	}

	err = s.store.CreateHighlights(hs)
	if err != nil {
		log.Println("Error creating highlights: ", err)
		return err
	}

	return nil
}
