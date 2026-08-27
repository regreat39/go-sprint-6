package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectAndConvert(input string) (string, error) {
	if input == "" {
		return "", fmt.Errorf("empty input string")
	}

	isMorse := true
	for _, ch := range input {
		if !strings.ContainsRune(".- ", ch) {
			isMorse = false
			break
		}
	}
	if isMorse {
		return morse.ToText(input), nil
	}
	return morse.ToMorse(input), nil
}
