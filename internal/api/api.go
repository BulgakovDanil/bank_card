package api

import (
	"context"
	"net/http"
	"time"

	"github.com/BulgakovDanil/bank_card/internal/db"
	"github.com/jmoiron/sqlx"
)

// database - переменная для подключения к бд
var database *sqlx.DB

// Init - функция настраивает все маршруты и сохраняет подключение к бд
func Init(DB *sqlx.DB) {
	database = DB
	http.HandleFunc("/", Index)
	http.HandleFunc("/register", Register)
	http.HandleFunc("/login", Login)
}

// RequestTimeout - функция создает контекст с 5-секундным таймером, чтобы запросы к бд не висели бесконечно
func RequestTimeout(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 5*time.Second)
}

// NewSession - вспомогательная функция для создания сессии и установки куки
// Возвращает: ошибку, если не удалось создать токен иили сохранить сессию в бд
func NewSession(ctx context.Context, id string, database *sqlx.DB, w http.ResponseWriter) error {

	//Создаем сессию в бд и получаем токен
	sessionToken, err := db.CreateSession(ctx, id, database)
	if err != nil {
		return err
	}

	//Создаем куки
	cookie := http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		MaxAge:   86400,
	}

	//Устанавливаем куку
	http.SetCookie(w, &cookie)

	return nil
}
