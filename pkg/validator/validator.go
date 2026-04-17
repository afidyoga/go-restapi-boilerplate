// Package validator wraps go-playground/validator with human-readable messages.
package validator

import (
	"fmt"
	"strings"
	"sync"

	govalidator "github.com/go-playground/validator/v10"

	"github.com/afidyoga/go-restapi-boilerplate/pkg/response"
)

var (
	once     sync.Once
	validate *govalidator.Validate
)

func instance() *govalidator.Validate {
	once.Do(func() {
		validate = govalidator.New()
		// Use JSON field names instead of struct field names in errors
		validate.RegisterTagNameFunc(func(fld interface{ Tag(string) string }) string {
			name := strings.SplitN(fld.Tag("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	})
	return validate
}

// Validate runs struct validation and returns human-readable field errors.
func Validate(s interface{}) []response.ValidationErrorDetail {
	err := instance().Struct(s)
	if err == nil {
		return nil
	}

	var details []response.ValidationErrorDetail
	for _, e := range err.(govalidator.ValidationErrors) {
		details = append(details, response.ValidationErrorDetail{
			Field:   e.Field(),
			Message: humanize(e),
		})
	}
	return details
}

func humanize(e govalidator.FieldError) string {
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", e.Field())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", e.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", e.Field(), e.Param())
	case "max":
		return fmt.Sprintf("%s must not exceed %s characters", e.Field(), e.Param())
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", e.Field(), e.Param())
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", e.Field(), e.Param())
	case "url":
		return fmt.Sprintf("%s must be a valid URL", e.Field())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", e.Field(), e.Param())
	default:
		return fmt.Sprintf("%s failed validation: %s", e.Field(), e.Tag())
	}
}
