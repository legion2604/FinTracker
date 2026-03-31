package middleware

import (
	"FinTracker/internal/security"
	"context"
	"log"
	"net/http"
)

type contextKeyType string

const UserIDKey contextKeyType = "user_id"

func JWTAuthMiddleware(sec security.Security) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Получаем токен из куки
			cookie, err := r.Cookie("access_token")
			if err != nil || cookie.Value == "" {
				log.Println("No access token:", err)
				http.Error(w, `{"error": "No access token"}`, http.StatusUnauthorized)
				return
			}

			// 2. Проверяем токен
			claims, err := sec.VerifyJwtToken(cookie.Value)
			if err != nil {
				log.Println("Invalid token:", err)
				http.Error(w, `{"error": "Invalid or expired token"}`, http.StatusUnauthorized)
				return
			}

			// 3. Записываем ID пользователя в контекст запроса
			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)

			// 4. Передаем управление дальше с новым контекстом
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserIDFromContext(r *http.Request) int {
	if id, ok := r.Context().Value(UserIDKey).(int); ok {
		return id
	}
	return 0
}
