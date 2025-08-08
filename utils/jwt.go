package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"task-manager/constants"
	"task-manager/models"

	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTClaim struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func GenerateJWT(UserId int, email string) (string, error) {
	secretKey := os.Getenv("JWT_SECRET")

	claims := jwt.MapClaims{
		"user_id": UserId,
		"email":   email,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(secretKey))

	if err != nil {
		return "", err
	}

	return signedToken, nil
}

type contextKey string

const UserIDKey contextKey = "userID"

func JWTAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			json.NewEncoder(w).Encode(models.ApiResponse{
				StatusCode:    0,
				StatusMessage: constants.UnauthorizedAccess,
			})
			return 
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		secretKey := os.Getenv("JWT_SECRET")

		token, err := jwt.ParseWithClaims(tokenStr, &JWTClaim{}, func(t *jwt.Token) (any, error) {
			return []byte(secretKey), nil
		})

		if err != nil || !token.Valid {
			fmt.Println("Invalid token ", err)
			json.NewEncoder(w).Encode(models.ApiResponse{
				StatusCode:    0,
				StatusMessage: constants.UnauthorizedAccess,
			})
			return
		}

		claims, ok := token.Claims.(*JWTClaim)

		if !ok {
			json.NewEncoder(w).Encode(
				models.ApiResponse{
					StatusMessage: constants.UnauthorizedAccess,
					StatusCode:    0,
				})
			return
		}
		ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
