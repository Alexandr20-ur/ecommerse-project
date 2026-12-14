package validation

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Допустимые буквы в госномере РФ (кириллица)
const allowedPlateLetters = "АВЕКМНОРСТУХ"

var (
	// Легковой: А123БВ77 или А123БВ777
	// 1 буква + 3 цифры + 2 буквы + 2-3 цифры региона
	carPlateRe = regexp.MustCompile(`^[АВЕКМНОРСТУХ]\d{3}[АВЕКМНОРСТУХ]{2}\d{2,3}$`)

	// Прицеп/мото: АБ123477
	// 2 буквы + 4 цифры + 2-3 цифры региона
	trailerPlateRe = regexp.MustCompile(`^[АВЕКМНОРСТУХ]{2}\d{4}\d{2,3}$`)
)

// NormalizePlate приводит номер к каноническому виду:
// - убирает пробелы, дефисы, точки
// - переводит латиницу в кириллицу (визуальные двойники)
// - приводит к верхнему регистру
func NormalizePlate(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.NewReplacer(" ", "", "-", "", ".", "").Replace(s)
	s = strings.Map(func(r rune) rune {
		// латиница → кириллица
		switch r {
		case 'A':
			return 'А'
		case 'B':
			return 'В'
		case 'E':
			return 'Е'
		case 'K':
			return 'К'
		case 'M':
			return 'М'
		case 'H':
			return 'Н'
		case 'O':
			return 'О'
		case 'P':
			return 'Р'
		case 'C':
			return 'С'
		case 'T':
			return 'Т'
		case 'Y':
			return 'У'
		case 'X':
			return 'Х'
		}
		return r
	}, s)
	return s
}

// IsValidPlate проверяет, является ли строка валидным госномером РФ
// (легковой или прицеп/мото).
func IsValidPlate(s string) bool {
	plate := NormalizePlate(s)
	n := utf8.RuneCountInString(plate)
	matched := carPlateRe.MatchString(plate) || trailerPlateRe.MatchString(plate)

	if n < 8 || n > 9 {
		return false
	}
	return matched
}
