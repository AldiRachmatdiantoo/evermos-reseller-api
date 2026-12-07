package validator

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var v = newValidator()

func newValidator() *validator.Validate {
	val := validator.New(validator.WithRequiredStructEnabled())
	// Pakai nama field JSON di pesan error, bukan nama field Go.
	val.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return f.Name
		}
		return name
	})
	return val
}

// Struct memvalidasi s dan mengembalikan daftar pesan error (nil jika valid).
func Struct(s any) []string {
	err := v.Struct(s)
	if err == nil {
		return nil
	}
	var ves validator.ValidationErrors
	if !errors.As(err, &ves) {
		return []string{err.Error()}
	}
	msgs := make([]string, 0, len(ves))
	for _, fe := range ves {
		msgs = append(msgs, message(fe))
	}
	return msgs
}

func message(fe validator.FieldError) string {
	f := fe.Field()
	switch fe.Tag() {
	case "required":
		return f + " wajib diisi"
	case "email":
		return f + " harus berupa email yang valid"
	case "numeric":
		return f + " harus berupa angka"
	case "min", "max":
		word := map[string]string{"min": "minimal", "max": "maksimal"}[fe.Tag()]
		switch fe.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map:
			return fmt.Sprintf("%s %s %s item", f, word, fe.Param())
		case reflect.String:
			return fmt.Sprintf("%s %s %s karakter", f, word, fe.Param())
		default:
			return fmt.Sprintf("%s %s %s", f, word, fe.Param())
		}
	case "gt":
		return fmt.Sprintf("%s harus lebih dari %s", f, fe.Param())
	case "gte":
		return fmt.Sprintf("%s minimal %s", f, fe.Param())
	case "oneof":
		return fmt.Sprintf("%s harus salah satu dari: %s", f, fe.Param())
	default:
		return f + " tidak valid"
	}
}
