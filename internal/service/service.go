package service

import "github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"

func IsMorse(s string) bool {
	for _, ch := range s {
		switch ch {
		case ' ', '.', '-':
		default:
			return false
		}
	}

	return true
}

func ConvertData(s string) string {
	if IsMorse(s) {
		return morse.ToText(s)
	}

	return morse.ToMorse(s)
}
