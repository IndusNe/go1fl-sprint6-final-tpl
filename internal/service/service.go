package service

import (
	"log"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Service(text string) string {
	if len(text) == 0 {
		log.Fatal("файл не содержит символов")
	}
	//Replace morse symbols
	textCheck := text
	textCheck = strings.ReplaceAll(textCheck, ".", "")
	textCheck = strings.ReplaceAll(textCheck, "-", "")
	textCheck = strings.ReplaceAll(textCheck, " ", "")

	if len(textCheck) == 0 {
		return morse.ToText(text)
	}

	return morse.ToMorse(text)
}
