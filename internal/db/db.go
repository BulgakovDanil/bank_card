package db

import (
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/BulgakovDanil/bank_card/internal/config"

	_ "github.com/lib/pq"
)

// shema - sql скрипт для создания таблиц в бд, если они еще не существуют
// users - пользовательские данные
// user_service_data - сервисные данные пользователя
// user_cards - данные банковских карт пользователя
const schema = `
CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
	first_name VARCHAR(50) NOT NULL,
	last_name VARCHAR(50) NOT NULL,
	username VARCHAR(50) NOT NULL UNIQUE 
);

CREATE TABLE IF NOT EXISTS user_service_data(
	user_id INTEGER NOT NULL,
	password VARCHAR(255) NOT NULL,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS sessions (
	token VARCHAR(64) PRIMARY KEY,
	user_id INTEGER NOT NULL,
	created_at TIMESTAMPTZ DEFAULT NOW(),
	expires_at TIMESTAMPTZ NOT NULL,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
)

CREATE TABLE IF NOT EXISTS user_cards (
	id SERIAL PRIMARY KEY,
	user_id INTEGER NOT NULL,
	card_number VARCHAR(22) NOT NULL UNIQUE,
	card_number_last4 VARCHAR(4) NOT NULL,
	card_brand VARCHAR(20) NOT NULL,
	expiry_month SMALLINT NOT NULL,
	expiry_year SMALLINT NOT NULL,
	balance NUMERIC(12,2) DEFAULT 0.00,
	FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
)`

// Init - функция для инициализации подключения и создания таблиц
// Возвращает: указатель на обьект *sqlx.DB для работы с бд, ошибку для проверки подключения или создания таблиц
func Init() (*sqlx.DB, error) {

	//Получаем строку подключения к бд
	dns := config.New().DBConfig()

	//Устанавливаем соединение с PostgreSQL
	db, err := sqlx.Connect("postgres", dns)
	if err != nil {
		return nil, fmt.Errorf("filed to open database: %v", err)
	}

	//Проверяем соединение с бд
	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("no connection with db: %v", err)
	}

	//Создаем таблицы (если они еще не созадны)
	_, err = db.Exec(schema)
	if err != nil {
		db.Close() //Закрываем бд при ошибке
		return nil, fmt.Errorf("error creating the table: %v", err)
	}

	//Возвращаем обьект соединения
	return db, nil
}
