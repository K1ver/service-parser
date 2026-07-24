package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// IdentifyAndConvertTextFormat определяет формат данных и конвертирует их в формате текст=морзе и наоборот
func IdentifyAndConvertTextFormat(text string) (string, error) {
	if text == "" {
		return "", errors.New("empty text")
	}

	if isMorse(text) {
		return morse.ToText(text), nil
	}

	return morse.ToMorse(text), nil
}

func isMorse(text string) bool {
	f := func(r rune) bool {
		return r != ' ' && r != '-' && r != '.'
	}

	return !strings.ContainsFunc(text, f)
}
