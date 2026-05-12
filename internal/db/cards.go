package db

import (
	"context"
	"fmt"

	"github.com/BulgakovDanil/bank_card/internal/models"
	"github.com/jmoiron/sqlx"
)

func SearchCards(ctx context.Context, id string, db *sqlx.DB) ([]models.UserCards, error) {

	query := `
		SELECT * FROM user_cards WHERE user_id = $1
	`

	var cards []models.UserCards

	err := db.SelectContext(ctx, &cards, query, id)
	if err != nil {
		return nil, fmt.Errorf("error search a cards: %v", err)
	}

	return cards, nil
}
