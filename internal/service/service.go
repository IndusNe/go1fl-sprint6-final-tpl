package service

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
	"strings"
)

func AutoConvert(input string) (string, error) {
	if isMorseCode(input) {
		return morse.ToText(input), nil
	}
	return morse.ToMorse(input), nil
}

func isMorseCode(input string) bool {
	lines := strings.Split(input, "\n")
	for _, line := range lines {
		words := strings.Split(line, " ")
		for _, word := range words {
			if word == "" {
				continue
			}
			if !strings.Contains(word, "-") && !strings.Contains(word, ".") {
				return false
			}
			for _, char := range word {
				if char != '-' && char != '.' && char != ' ' && char != '\n' && char != '\r' {
					return false
				}
			}
		}
	}
	return true
}
