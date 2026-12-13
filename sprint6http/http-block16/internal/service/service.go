package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutoConvert(str string) (string, error) {
	clean := strings.TrimSpace(str)
	if clean == "" {
		err := errors.New("invalid input")
		return "", err
	}
	result := strings.Trim(clean, ". -")
	if result == "" {
		out := morse.ToText(clean)
		return out, nil
	} else {
		out := morse.ToMorse(clean)
		return out, nil
	}
}
