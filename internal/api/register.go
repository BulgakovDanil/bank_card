package api

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/BulgakovDanil/bank_card/internal/db"
	"github.com/BulgakovDanil/bank_card/internal/models"
	"gopkg.hlmpn.dev/pkg/argon2password"
)

// Register - функция обрабатывает запросы на регистрацию пользователя
func Register(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		//Отдаем HTML страницу с формой регистрации
		get(w, "../../web/register.html")
	case http.MethodPost:
		//Обрабатываем отправленные данные формы
		postRegister(w, r)
	default:
		//Возвращаем 405 для неподдерживаемых методов
		http.Error(w, "method not alowed", http.StatusMethodNotAllowed)
		return
	}
}

// postRegister - функиця обрабатывает данные формы, сохраняет их в бд и создает сессию
func postRegister(w http.ResponseWriter, r *http.Request) {

	//Создаем контекс с таймаутом
	ctx, cancel := RequestTimeout(r)
	defer cancel() //Гарантируем осовбожденме ресурсов контекста

	//Парсим форму
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	//Извлекаем и очищаем от пробелов данные пользователя
	firstName := strings.TrimSpace(r.FormValue("first_name"))
	lastName := strings.TrimSpace(r.FormValue("last_name"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	//Валидируем поля
	err = validUserData(firstName, lastName, username, password)
	if err != nil {
		//Возвращаем пользователю сообщение об ошибке
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	//Хешируем пароль с использованием Argon2
	hashedPassword, err := argon2password.Hash(password)
	if err != nil {
		log.Printf("Failed to hash password: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	//Создаем обьект пользователя
	u := models.User{
		FirstName: firstName,
		LastName:  lastName,
		Username:  username,
	}

	//Начинаем транзакцию для добавления пользователя и пароля, чтобы не получить пользователя без пароля
	tx, err := database.BeginTxx(ctx, nil)
	if err != nil {
		log.Printf("Failed to begin transaction: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	//Гарантируем откат транзакции в случае ошибки
	defer tx.Rollback()

	//Сохраняем пользователя в бд и получаем его id
	id, err := db.AddUser(ctx, u, tx)
	if err != nil {
		log.Printf("error adding a user to the database: %v", err)
		http.Error(w, fmt.Sprintf("error adding a user to the database: %v", err), http.StatusInternalServerError)
		return
	}

	//Создаем обьект с данными пользователя(хеш пароля, id)
	p := models.UserServiceData{
		UserID:   id,
		Password: hashedPassword,
	}

	//Созраняем данные пользователя в бд
	err = db.AddPassword(ctx, p, tx)
	if err != nil {
		log.Printf("error adding a password to the database: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	//Заканчиваем транзакцию
	err = tx.Commit()
	if err != nil {
		log.Printf("Failed to commit transaction: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	//Создаем сессию
	err = NewSession(ctx, id, database, w)
	if err != nil {
		log.Printf("failed create session: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}

	//Перенаправяем на страницу с данными карт пользователя
	http.Redirect(w, r, "/cards", http.StatusSeeOther)
}

// validUserData - проверяет корректность введенных пользовательскких данных
func validUserData(firstName, lastName, username, password string) error {

	//Проверяем поля на заполнение
	if firstName == "" || lastName == "" || username == "" || password == "" {
		return fmt.Errorf("all fields are required")
	}

	//Проверяем допустимую длину username
	if len(username) < 3 || len(username) > 50 {
		return fmt.Errorf("username must be 3–50 characters")
	}

	//Проверяем минимальную длину пароля
	if len(password) < 6 {
		return fmt.Errorf("password must be at least 6 characters")
	}

	//Все проверки успешно пройдены
	return nil
}
