package api

import (
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func init() {
	validate.RegisterValidation("currency", func(fl validator.FieldLevel) bool {
		currency := fl.Field().String()
		switch currency {
		case "USD", "NGN", "EUR", "GBP":
			return true
		}
		return false
	})
}
