package models

//Users - структура соответствующая таблице users в бд
type User struct {
	ID        string `db:"id"`
	FirstName string `db:"first_name"`
	LastName  string `db:"last_name"`
	Username  string `db:"username"`
}

//UserServiceData - структура соответствующая таблицк user_service_data в бд
type UserServiceData struct {
	UserID   string `db:"user_id"`
	Password string `db:"password"`
}

type UserCards struct {
	ID              string `db:"id"`
	UserID          string `db:"user_id"`
	CardNumber      string `db:"card_number"`
	CardNumberLast4 string `db:"card_number_last4"`
	CardBrand       string `db:"card_brand"`
	ExpiryMonth     string `db:"expiry_month"`
	ExpiryYear      string `db:"expiry_year"`
	Balance         string `db:"balance"`
}
