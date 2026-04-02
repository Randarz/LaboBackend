package middlewares

import (
	"net/http"
	"strings"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
)

var SECRET_KEY = []byte("mysecretkey")

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Missing token"))
			return
		}

		// format: Bearer TOKEN
		tokenString := strings.Split(authHeader, " ")
		if len(tokenString) != 2 {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Invalid token format"))
			return
		}

		claims := jwt.MapClaims{}

		token, err := jwt.ParseWithClaims(tokenString[1], claims, func(token *jwt.Token) (interface{}, error) {
			return SECRET_KEY, nil
		})

		if err != nil || !token.Valid {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Invalid token"))
			return
		}

		// simpan user_id ke request context
		userID := int(claims["user_id"].(float64))
		r.Header.Set("user_id", strconv.Itoa(userID))
		r.Header.Set("role", claims["role"].(string))

		next(w, r)
	}
}