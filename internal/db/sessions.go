package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
)

// CreateSession - функция создает новую сессию для пользователя с токеном и возвращает его или ошибку
func CreateSession(ctx context.Context, id string, db *sqlx.DB) (string, error) {

	//Создаем пустой слай 32 байта
	tokenBytes := make([]byte, 32)
	//Заполняем слайс случайными байтами
	_, err := rand.Read(tokenBytes)
	if err != nil {
		log.Print(err)
		return "", fmt.Errorf("error created a token")
	}

	//Преобразуем слайс в hex-строку(64 символа)
	token := hex.EncodeToString(tokenBytes)

	query := `
		INSERT INTO sessions (token, user_id, expires_at) VALUES ($1, $2, $3)
	`

	//Сессия истекает через 24 часа
	expiresAt := time.Now().Add(24 * time.Hour)

	//Выполняем запрос с контекстом
	_, err = db.ExecContext(ctx, query, token, id, expiresAt)
	if err != nil {
		return "", fmt.Errorf("request execution error: %v", err)
	}

	//Возвращаем токен
	return token, nil

}

func SearchUserID(ctx context.Context, token string, db *sqlx.DB) (string, error) {

	query := `
		SELECT user_id FROM sessions WHERE token = $1
	`

	var id string

	err := db.GetContext(ctx, &id, query, token)
	if err != nil {
		return "", fmt.Errorf("error search a user id: %s", err)
	}

	return id, nil
}
