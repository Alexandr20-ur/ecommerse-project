package pdf

import (
	"ecommerce/internal/vk/domain"
	"fmt"
	"strconv"
	"strings"
)

// ParseWorkLine — "Название | цена"
func ParseWorkLine(raw string) (domain.DraftItem, error) {
	parts := splitPipe(raw)
	if len(parts) < 2 {
		return domain.DraftItem{}, fmt.Errorf("format: Название | цена")
	}
	price, err := parsePrice(parts[1])
	if err != nil {
		return domain.DraftItem{}, err
	}
	name := strings.TrimSpace(parts[0])
	if name == "" {
		return domain.DraftItem{}, fmt.Errorf("empty name")
	}
	return domain.DraftItem{
		ItemType: domain.ActItemTypeWork,
		Name:     name,
		Price:    price,
		Quantity: 1,
	}, nil
}

// ParseWorkLines — одна или несколько строк работ (через перевод строки).
func ParseWorkLines(raw string) ([]domain.DraftItem, error) {
	lines := splitLines(raw)
	if len(lines) == 0 {
		return nil, fmt.Errorf("empty")
	}
	items := make([]domain.DraftItem, 0, len(lines))
	for i, line := range lines {
		item, err := ParseWorkLine(line)
		if err != nil {
			return nil, fmt.Errorf("строка %d (%q): %w", i+1, line, err)
		}
		items = append(items, item)
	}
	return items, nil
}

// ParsePartLine — "Название | цена | кол-во" (кол-во опционально, default 1)
func ParsePartLine(raw string) (domain.DraftItem, error) {
	parts := splitPipe(raw)
	if len(parts) < 2 {
		return domain.DraftItem{}, fmt.Errorf("format: Название | цена | кол-во")
	}
	price, err := parsePrice(parts[1])
	if err != nil {
		return domain.DraftItem{}, err
	}
	qty := 1
	if len(parts) >= 3 {
		qty, err = strconv.Atoi(strings.TrimSpace(parts[2]))
		if err != nil || qty < 1 {
			return domain.DraftItem{}, fmt.Errorf("invalid quantity")
		}
	}
	name := strings.TrimSpace(parts[0])
	if name == "" {
		return domain.DraftItem{}, fmt.Errorf("empty name")
	}
	return domain.DraftItem{
		ItemType: domain.ActItemTypePart,
		Name:     name,
		Price:    price,
		Quantity: qty,
	}, nil
}

// ParsePartLines — одна или несколько строк запчастей.
func ParsePartLines(raw string) ([]domain.DraftItem, error) {
	lines := splitLines(raw)
	if len(lines) == 0 {
		return nil, fmt.Errorf("empty")
	}
	items := make([]domain.DraftItem, 0, len(lines))
	for i, line := range lines {
		item, err := ParsePartLine(line)
		if err != nil {
			return nil, fmt.Errorf("строка %d (%q): %w", i+1, line, err)
		}
		items = append(items, item)
	}
	return items, nil
}

func splitLines(raw string) []string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	chunks := strings.Split(raw, "\n")
	out := make([]string, 0, len(chunks))
	for _, c := range chunks {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		out = append(out, c)
	}
	return out
}

func splitPipe(raw string) []string {
	raw = strings.TrimSpace(raw)
	chunks := strings.Split(raw, "|")
	out := make([]string, 0, len(chunks))
	for _, c := range chunks {
		out = append(out, strings.TrimSpace(c))
	}
	return out
}

func parsePrice(raw string) (float64, error) {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, ",", ".")
	s = strings.TrimSuffix(s, "₽")
	s = strings.TrimSpace(s)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("invalid price")
	}
	return v, nil
}
