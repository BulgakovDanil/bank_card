package api

import (
	"log"
	"net/http"
	"strings"

	"github.com/BulgakovDanil/bank_card/internal/db"
	"gopkg.hlmpn.dev/pkg/argon2password"
)

// Login - функция обрабатывает запросы на вход в систему
func Login(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		//Отдаем HTML страницу с формой регистрации
		get(w, "../../web/login.html")
	case http.MethodPost:
		//Обрабатываем отправленную форму
		postLogin(w, r)
	default:
		//Возвращаем 405 для неподдерживаемых методов
		http.Error(w, "method not alowed", http.StatusMethodNotAllowed)
		return
	}
}

// postLogin - функция обрабатывает запрос на аутенфикацию.
// Проверяет существование пользователя, сверяет пароль и создает сессию
func postLogin(w http.ResponseWriter, r *http.Request) {

	//Создаем контекс с таймаутом
	ctx, cancel := RequestTimeout(r)
	defer cancel() //Гарантируем осовбожденме ресурсов контекста

	//Парсим форму
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	//Извлекаем username из формы
	username := strings.TrimSpace(r.FormValue("username"))

	//Ищем поользователя в бд по username
	id, err := db.SearchID(ctx, username, database)
	if err != nil {
		log.Printf("error searching a user: %v", err)
		http.Error(w, "invalid username or password", http.StatusBadRequest)
		return
	}

	//Получаем хеш пароля из бд по id пользователя
	password, err := db.SearchPassword(ctx, id, database)
	if err != nil {
		log.Printf("error search a password: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	//Сравниваем введенный пароль с хешем из бд с помощью Argon2
	valid, err := argon2password.ComparePW(r.FormValue("password"), password)
	if err != nil {
		log.Printf("compare password: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	//Пароль не совпал - отказываем в доступе
	if !valid {
		http.Error(w, "invalid username or password", http.StatusBadRequest)
		return
	}

	//Пароль совпал - создаем сессию
	err = NewSession(ctx, id, database, w)
	if err != nil {
		log.Printf("failed create session: %s", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	//Перенаправляем на страницу с картами
	http.Redirect(w, r, "/cards", http.StatusSeeOther)

}
