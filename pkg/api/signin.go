package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWT-секрет - хеш текущего пароля + строка
func jwtSecret() []byte {
	pass := os.Getenv("TODO_PASSWORD")
	return []byte("scheduler-secret-" + pass)
}

// signinRequest структура запроса на аутентификацию
type signinRequest struct {
	Password string `json:"password"`
}

// signinResponse структура ответа
type signinResponse struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

// signInHandler обработчик POST /api/signin
func signInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req signinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ошибка чтения запроса"})
		return
	}

	expectedPass := os.Getenv("TODO_PASSWORD")
	if expectedPass == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Пароль не установлен"})
		return
	}

	if req.Password != expectedPass {
		writeJSON(w, http.StatusUnauthorized, signinResponse{Error: "Неверный пароль"})
		return
	}

	// Формируем JWT-токен
	hash := sha256.Sum256([]byte(expectedPass))
	hashHex := hex.EncodeToString(hash[:])

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"password_hash": hashHex,
		"exp":           time.Now().Add(8 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Ошибка генерации токена"})
		return
	}

	writeJSON(w, http.StatusOK, signinResponse{Token: tokenString})
}

// Функция authMiddleware проверяет аутентификацию, если задан пароль в окружении
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) == 0 {
			// Пароль не установлен - пропускаем без проверки
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil || cookie.Value == "" {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		// Валидируем JWT-токен
		token, err := jwt.Parse(cookie.Value, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret(), nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		// Сравниваем хеш пароля из токена с текущим паролем
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		tokenHash, ok := claims["password_hash"].(string)
		if !ok {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		currentHash := sha256.Sum256([]byte(pass))
		currentHashHex := hex.EncodeToString(currentHash[:])

		if tokenHash != currentHashHex {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	})
}
