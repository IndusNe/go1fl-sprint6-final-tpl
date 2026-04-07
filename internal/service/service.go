package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyInput = errors.New("empty input")

func Convert(data string) (string, error) {
	data = strings.TrimSpace(data)
	if data == "" {
		return "", ErrEmptyInput
	}

	if isMorse(data) {
		return morse.ToText(data), nil
	}

	return morse.ToMorse(data), nil
}

func isMorse(data string) bool {
	for _, r := range data {
		switch r {
		case '.', '-', '/', ' ', '\n', '\r', '\t':
		default:
			return false
		}
	}
	return true
}
