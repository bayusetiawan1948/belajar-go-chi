package handler

import (
	"encoding/json"
	"net/http"

	"github.com/bayusetiawan1948/belajar-go-chi/service"
)

type AuthHandler struct {
	Service *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{Service: service}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var auth struct {
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	deviceId := r.Header.Get("Device-Id")
	if deviceId == "" {
		jsonResponse(w, http.StatusBadRequest, "05", "device id tidak ditemukan", nil)
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&auth); err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "invalid request", "")
		return
	}
	res, err := h.Service.Login(w, auth.Name, auth.Password, deviceId)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "gagal", err)
		return
	}
	jsonResponse(w, http.StatusCreated, "00", "Berhasil Login", res)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	deviceId := r.Header.Get("Device-Id")
	if deviceId == "" {
		jsonResponse(w, http.StatusBadRequest, "05", "device id tidak ditemukan", nil)
		return
	}
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "cookie tdak ditemukan", nil)
		return
	}
	res, err := h.Service.Refresh(w, deviceId, cookie.Value)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "gagal", err)
		return
	}
	jsonResponse(w, http.StatusCreated, "00", "Berhasil Update atau refresh", res)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	deviceId := r.Header.Get("Device-Id")
	if deviceId == "" {
		jsonResponse(w, http.StatusBadRequest, "05", "device id tidak ditemukan", nil)
		return
	}
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "cooke tdak ditemukan", nil)
		return
	}
	res, err := h.Service.Logout(w, deviceId, cookie.Value)
	if err != nil {
		jsonResponse(w, http.StatusBadRequest, "05", "gagal", err)
		return
	}
	jsonResponse(w, http.StatusOK, "00", "Berhasil Logout", res)
}
