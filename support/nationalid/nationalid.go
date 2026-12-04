package nationalid

import (
	"context"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

const invalidMessage = "کد ملی معتبر نیست."

func Normalize(value string) string {
	return strings.Map(func(digit rune) rune {
		switch {
		case digit >= '۰' && digit <= '۹':
			return '0' + digit - '۰'
		case digit >= '٠' && digit <= '٩':
			return '0' + digit - '٠'
		default:
			return digit
		}
	}, strings.TrimSpace(value))
}

func IsValid(value string) bool {
	code := Normalize(value)
	if len(code) != 10 {
		return false
	}

	allSame := true
	for i := range code {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
		if code[i] != code[0] {
			allSame = false
		}
	}
	if allSame {
		return false
	}

	sum := 0
	for i := 0; i < 9; i++ {
		sum += int(code[i]-'0') * (10 - i)
	}

	remainder := sum % 11
	checkDigit := remainder
	if remainder >= 2 {
		checkDigit = 11 - remainder
	}

	return int(code[9]-'0') == checkDigit
}

func ValidationRule() rule.Func {
	return rule.Func(func(_ context.Context, field validation.Field) error {
		if IsValid(field.String()) {
			return nil
		}

		return field.Fail(invalidMessage)
	})
}
