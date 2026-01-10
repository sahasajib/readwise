package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type APIServer struct {
	addr    string
	storage *PGStorage
}

func NewAPIServer(addr string, storage *PGStorage) *APIServer {
	return &APIServer{addr: addr, storage: storage}
}

func (s *APIServer) Run() {
	router := mux.NewRouter()
	subRouter := router.PathPrefix("/api/v1").Subrouter()

	store := NewStore(s.storage)
	service := NewService(store)
	service.RegisterRoutes(subRouter)

	log.Println("Starting API server on ", s.addr)

	log.Fatal(http.ListenAndServe(s.addr, subRouter))
}
