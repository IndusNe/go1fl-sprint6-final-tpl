package service

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
	"strings"
)

func isMorse(s string) bool {
	idx := strings.IndexFunc(s, func(r rune) bool {
		return r != '.' && r != '-' && r != ' '
	})
	return idx == -1
}

func ToggleMorse(s string) string {
	if isMorse(s) {
		return morse.ToText(s)
	}
	return morse.ToMorse(s)
}
