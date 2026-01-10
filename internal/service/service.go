package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(input string) string {
	validSymbols := func(r rune) bool {
		return r != '.' && r != '-' && r != ' '
	}
	if strings.ContainsFunc(input, validSymbols) {
		return morse.ToMorse(input)
	} else {
		return morse.ToText(input)
	}
}
