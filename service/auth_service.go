package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/bayusetiawan1948/belajar-go-chi/model"
	"github.com/bayusetiawan1948/belajar-go-chi/pkg/snowflake"
	"github.com/bayusetiawan1948/belajar-go-chi/pkg/token"
	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	AuthModel model.AuthModel
	UserModel model.UserModel
}

func NewAuthService(modelAuth model.AuthModel, modelUser model.UserModel) *AuthService {
	return &AuthService{AuthModel: modelAuth, UserModel: modelUser}
}

func (s AuthService) Login(w http.ResponseWriter, name string, password string, deviceId string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// check user is any
	users, err := s.UserModel.FindAll(ctx, name, "name", "desc")
	// validate user credentials
	if err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return nil, errors.New("User tidak ditemukan")
	}
	user := users[0]
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, errors.New("Password salah")
	}
	// generate access token and refresh token hash
	accessToken, err := token.GenerateAccessToken(int(user.Id))
	if err != nil {
		return nil, err
	}
	refreshToken, err := token.GenerateRefreshToken(int(user.Id))
	if err != nil {
		return nil, err
	}
	hashed := sha256.Sum256([]byte(refreshToken)) // fixed 32 bytes
	refreshHash, err := bcrypt.GenerateFromPassword(hashed[:], bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	// generate and prepare auth model data
	createdAt := time.Now()
	expiredAt := createdAt.Add(7 * 24 * time.Hour)
	snowflake, _ := snowflake.New(1, time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	snowflakeId := snowflake.NextID()
	data := model.Auth{
		Id:               strconv.FormatUint(snowflakeId, 10),
		UserId:           strconv.FormatInt(user.Id, 10),
		DeviceId:         deviceId,
		RefreshTokenHash: string(refreshHash),
		ExpiredAt:        expiredAt,
		CreatedAt:        createdAt,
	}
	// save to database
	_, err = s.AuthModel.CreateOrUpdate(ctx, &data)
	if err != nil {
		return nil, err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		Expires:  data.ExpiredAt,
	})
	return map[string]string{
		"access_token": accessToken,
	}, nil
}

func (s AuthService) Refresh(w http.ResponseWriter, deviceId string, cookie string) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(cookie, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte("REFRESH_SECRET_KEY"), nil
	})
	if err != nil {
		return nil, err
	}
	userID := int(claims["sub"].(float64))
	users, err := s.UserModel.FindAll(ctx, strconv.Itoa(userID), "name", "asc")
	if err != nil {
		return nil, err
	}
	user := users[0]
	// generate access token and refresh token hash
	accessToken, err := token.GenerateAccessToken(int(user.Id))
	if err != nil {
		return nil, err
	}
	refreshToken, err := token.GenerateRefreshToken(int(user.Id))
	if err != nil {
		return nil, err
	}
	hashed := sha256.Sum256([]byte(refreshToken)) // fixed 32 bytes
	refreshHash, err := bcrypt.GenerateFromPassword(hashed[:], bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	// generate and prepare auth model data
	createdAt := time.Now()
	expiredAt := time.Now().Add(7 * 24 * time.Hour)
	snowflake, _ := snowflake.New(1, time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	snowflakeId := snowflake.NextID()
	data := model.Auth{
		Id:               strconv.FormatUint(snowflakeId, 10),
		UserId:           strconv.FormatInt(user.Id, 10),
		DeviceId:         deviceId,
		RefreshTokenHash: string(refreshHash),
		ExpiredAt:        expiredAt,
		CreatedAt:        createdAt,
	}
	// save to database
	err = s.AuthModel.Update(ctx, &data)
	if err != nil {
		return nil, err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/auth",
	})
	return map[string]string{
		"access_token": accessToken,
	}, nil
}

func (s AuthService) Logout(w http.ResponseWriter, deviceId string, cookie string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(cookie, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte("REFRESH_SECRET_KEY"), nil
	})
	if err != nil {
		return "", err
	}
	err = s.AuthModel.Delete(ctx, deviceId)
	if err != nil {
		return "", err
	}
	return "Berhasil logout", nil
}
