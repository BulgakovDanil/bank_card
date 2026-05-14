package service

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"github.com/BulgakovDanil/bank_card/internal/models"
)

func Generate(brand string) (models.UserCards, error) {

	now := time.Now()
	expiryDate := now.AddDate(4, 0, 0)

	cardNumber := generateCardNumber(brand)
	if len(cardNumber) == 0 {
		return models.UserCards{}, fmt.Errorf("empty brand")
	}

	return models.UserCards{
		CardNumber:      cardNumber,
		CardNumberLast4: cardNumber[len(cardNumber)-4:],
		CardBrand:       brand,
		ExpiryMonth:     fmt.Sprintf("%02d", expiryDate.Month()),
		ExpiryYear:      strconv.Itoa(expiryDate.Year()),
		Balance:         0,
	}, nil

}

func generateCardNumber(brand string) string {
	prefix := brandPrefix(brand)
	if len(prefix) == 0 {
		return ""
	}

	number := prefix

	for i := len(prefix); i < 16; i++ {
		number += strconv.Itoa(rand.Intn(10))
	}

	return number
}

func brandPrefix(brand string) string {
	switch brand {
	case "Visa":
		return "4"
	case "МИР":
		return "22"
	default:
		return ""
	}
}
