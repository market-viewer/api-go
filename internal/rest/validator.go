package rest

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/market-viewer/api-go/internal/apperr"
	"github.com/market-viewer/api-go/internal/timezone"
)

type requestValidator struct{ v *validator.Validate }

const (
	usernameMin = 3
	usernameMax = 50
	passwordMin = 8
	passwordMax = 72

	deviceNameMin = 3
	deviceNameMax = 60
)

func newRequestValidator() *requestValidator {
	v := validator.New()

	// use the json name instead of the go name
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		return strings.Split(f.Tag.Get("json"), ",")[0]
	})

	//set the global limits to the vlaidtor
	v.RegisterAlias("username", fmt.Sprintf("required,min=%d,max=%d", usernameMin, usernameMax))
	v.RegisterAlias("password", fmt.Sprintf("required,min=%d,max=%d", passwordMin, passwordMax))
	v.RegisterAlias("devicename", fmt.Sprintf("required,min=%d,max=%d", deviceNameMin, deviceNameMax))

	// validate timezone - only those loaded from the json are valid
	v.RegisterValidation("timezone", func(fl validator.FieldLevel) bool {
		_, ok := timezone.Code(fl.Field().String())
		return ok
	})

	//validate enums
	v.RegisterValidation("enum", func(fl validator.FieldLevel) bool {
		e, ok := reflect.TypeAssert[interface{ Valid() bool }](fl.Field())
		return ok && e.Valid()
	})

	return &requestValidator{v: v}
}

func (r *requestValidator) Validate(i any) error {
	err := r.v.Struct(i)

	var verrs validator.ValidationErrors

	// if not a validation error but some other errror
	if !errors.As(err, &verrs) {
		return err
	}

	msgs := make([]string, 0, len(verrs))
	for _, fe := range verrs {
		msgs = append(msgs, fieldMessage(fe))
	}

	return apperr.BadRequest(strings.Join(msgs, "; "))

}

// convert the validaton field error to human readable output
func fieldMessage(fe validator.FieldError) string {
	switch fe.ActualTag() {
	case "required":
		return fe.Field() + " is required"
	case "min":
		return fe.Field() + " must be at least " + fe.Param() + unit(fe)
	case "max":
		return fe.Field() + " must be at most " + fe.Param() + unit(fe)
	case "eqfield":
		return fe.Field() + " must match " + fe.Param()
	case "oneof":
		return fe.Field() + " must be one of " + fe.Param()
	case "unique":
		return fe.Field() + " values must be unique"
	default:
		return fe.Field() + " is invalid"
	}
}

func unit(fe validator.FieldError) string {
	switch fe.Kind() {
	case reflect.String:
		return " character(s)"
	case reflect.Slice:
		return " elements(s)"
	default:
		return ""
	}
}
