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
	if strings.ContainsFunc(s, func(r rune) bool {
		return !strings.ContainsRune(".- ", r)
	}) {
		return morse.ToMorse(s), nil
	}
	return morse.ToText(s), nil
}
