package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse (input string) (bool, error){
	input = strings.TrimSpace(input)
	if input == ""{
		return false, errors.New("input is an empty string")
	}
	for _, r := range input {
		switch r{
		case '.', '-', ' ', '/':
			continue
		default:
			return false, nil
		}
	}
	return true, nil
}

func TranslationFunc (input string) (string, error){
	morseCheck, err := isMorse(input)
	if err != nil{
		return "", err
	}
	if morseCheck{
		return morse.ToText(input), nil
	}
	return morse.ToMorse(input), nil
}