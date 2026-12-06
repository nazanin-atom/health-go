package mobile

import (
	"context"
	"strings"
	"unicode"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

const invalidMessage = "ساختار شماره موبایل معتبر نیست."

// Normalize converts Persian and Arabic-Indic digits to Latin digits, removes
// common visual separators, and stores Iranian numbers in local 09xxxxxxxxx form.
func Normalize(value string) string {
	var normalized strings.Builder
	for _, digit := range strings.TrimSpace(value) {
		switch {
		case digit >= '۰' && digit <= '۹':
			normalized.WriteByte(byte('0' + digit - '۰'))
		case digit >= '٠' && digit <= '٩':
			normalized.WriteByte(byte('0' + digit - '٠'))
		case unicode.IsSpace(digit), digit == '-', digit == '(', digit == ')', digit == '.':
			continue
		default:
			normalized.WriteRune(digit)
		}
	}

	value = normalized.String()
	if strings.HasPrefix(value, "+98") {
		value = "0" + strings.TrimPrefix(value, "+98")
	}
	return value
}

// IsValid checks only the structure of an Iranian mobile number; it does not
// verify ownership or contact the number.
func IsValid(value string) bool {
	value = Normalize(value)
	if len(value) != 11 || !strings.HasPrefix(value, "09") {
		return false
	}
	for i := 2; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}

func ValidationRule() rule.Func {
	return rule.Func(func(_ context.Context, field validation.Field) error {
		if field.Value == nil || field.String() == "" || IsValid(field.String()) {
			return nil
		}
		return field.Fail(invalidMessage)
	})
}
