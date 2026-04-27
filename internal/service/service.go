package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(s string) bool {
	if strings.Contains(s, ".") || strings.Contains(s, "-"){
		return true
	}
	return false
}

// Convert узнает формат полученной строки и конвертирует ее в текст/морзе
func Convert(input string) (string, error) {
	input = strings.TrimSpace(input)

	if input == "" {
		return "", errors.New("empty input")
	}
	if isMorse(input) {
		return morse.ToText(input), nil
	}
	return morse.ToMorse(input), nil
}