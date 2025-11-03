package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/bayusetiawan1948/belajar-go-chi/model"
	"github.com/bayusetiawan1948/belajar-go-chi/service"
	"github.com/go-chi/chi/v5"
)

type BookHandler struct {
	Service *service.BookService
}

func NewBookHandler(service *service.BookService) *BookHandler {
	return &BookHandler{Service: service}
}

func parseIdParam(r *http.Request) (int, bool) {
	idStr := chi.URLParam(r, "id")
	var id int
	_, err := fmt.Sscanf(idStr, "%d", &id)
	return id, err == nil
}

type JSONResponse struct {
	RC      string      `json:"rc"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func jsonResponse(w http.ResponseWriter, status int, rc string, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	resp := JSONResponse{
		RC:      rc,
		Message: message,
		Data:    data,
	}

	json.NewEncoder(w).Encode(resp)
}

func (h *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var book model.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "invalid request", "")
		return
	}

	_, err := h.Service.Create(&book)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "gagal", err)
		return
	}

	jsonResponse(w, http.StatusCreated, "00", "Berhasil mengirimkan data buku", nil)
}

func (h *BookHandler) GetAllBook(w http.ResponseWriter, r *http.Request) {
	books, err := h.Service.GetBook()
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "gagal", err)
		return
	}

	jsonResponse(w, http.StatusCreated, "00", "Berhasil mengirimkan data buku", books)
}

func (h *BookHandler) GetSingleBook(w http.ResponseWriter, r *http.Request) {
	idParam, ok := parseIdParam(r)
	if !ok {
		jsonResponse(w, http.StatusBadRequest, "05", "invalid id parameter", nil)
		return
	}

	books, err := h.Service.GetSingleBook(int64(idParam))
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "gagal", err)
		return
	}

	jsonResponse(w, http.StatusCreated, "00", "Berhasil mendapatkan data buku", books)
}

func (h *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	var book model.Book
	idParam, ok := parseIdParam(r)
	if !ok {
		jsonResponse(w, http.StatusBadRequest, "05", "invalid id parameter", nil)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "invalid request", "")
		return
	}

	err := h.Service.UpdateBook(int64(idParam), &book)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "gagal", err)
		return
	}

	jsonResponse(w, http.StatusCreated, "00", "Berhasil mengubah data buku", nil)
}

func (h *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	idParam, ok := parseIdParam(r)
	if !ok {
		jsonResponse(w, http.StatusBadRequest, "05", "invalid id parameter", nil)
		return
	}

	err := h.Service.DeleteBook(int64(idParam))
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "gagal", err)
		return
	}

	jsonResponse(w, http.StatusCreated, "00", "Berhasil mengubah data buku", nil)
}
