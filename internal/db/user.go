package db

import (
	"context"
	"fmt"
	"log"

	"github.com/BulgakovDanil/bank_card/internal/models"
	"github.com/jmoiron/sqlx"
)

// AddUser - функция создает нового пользователя в бд
// Возвращает: id созданного пользователя или ошибку
func AddUser(ctx context.Context, m models.User, db *sqlx.Tx) (string, error) {
	query := `
		INSERT INTO users (first_name, last_name, username) VALUES ($1, $2, $3)
		RETURNING id
	`

	var id string
	err := db.QueryRowContext(ctx, query, m.FirstName, m.LastName, m.Username).Scan(&id)
	if err != nil {
		log.Print(err)
		return "", fmt.Errorf("request execution error: %v", err)
	}
	return id, nil
}

// AddPassword - функция создает запись с хэшированным паролем пользователя
// Возвращает: ошибку
func AddPassword(ctx context.Context, m models.UserServiceData, db *sqlx.Tx) error {
	query := `
		INSERT INTO user_service_data (user_id, password) VALUES ($1, $2)
	`
	_, err := db.ExecContext(ctx, query, m.UserID, m.Password)
	if err != nil {
		log.Print(err)
		return fmt.Errorf("request execution error: %v", err)
	}

	return nil
}

// SearchUser - функция ищет пользователя по username и возвращает его id или ошибку
func SearchID(ctx context.Context, username string, db *sqlx.DB) (string, error) {

	query := `
		SELECT id FROM users WHERE username = $1
	`
	var id string

	err := db.GetContext(ctx, &id, query, username)
	if err != nil {
		return "", fmt.Errorf("error search a id: %v", err)
	}

	return id, nil
}

// SearchPassword - функция ищет хеш пароля пользователя по id и возвращает его или ошибку
func SearchPassword(ctx context.Context, id string, db *sqlx.DB) (string, error) {

	query := `
		SELECT password FROM user_service_data WHERE user_id = $1
	`

	var password string

	err := db.GetContext(ctx, &password, query, id)
	if err != nil {
		return "", fmt.Errorf("error search a password: %v", err)
	}

	return password, nil
}

func SearchUser(ctx context.Context, id string, db *sqlx.DB) (models.User, error) {

	query := `
		SELECT first_name, last_name FROM users WHERE user_id = $1
	`

	var user models.User

	err := db.GetContext(ctx, &user, query, id)
	if err != nil {
		return models.User{}, fmt.Errorf("error search a user: %v", err)
	}

	return user, nil
}
