package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutoConvertMorse(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errors.New("файл пуст")
	}

	if isPlaintext(input) {
		return morse.ToMorse(input), nil
	}

	result := morse.ToText(input)

	if result == "" && input != "" {
		return "", errors.New("не удалось распознать формат данных")
	}

	return result, nil
}

func isPlaintext(input string) bool {
	for _, r := range input {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}

	return false
}
