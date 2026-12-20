package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertMorse(s string) (string, error) {
	if s == "" {
		return "", errors.New("input text is empty")
	}
	if strings.ContainsAny(strings.ToLower(s), "абвгдеёжзийклмнопрстуфхцчшщъыьэюя") {
		return morse.ToMorse(s), nil
	}
	return morse.ToText(s), nil
}
