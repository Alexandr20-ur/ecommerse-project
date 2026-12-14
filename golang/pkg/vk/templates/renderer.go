package templates

import (
	"bytes"
	"fmt"
	"text/template"
)

type Renderer struct {
	tmpl *template.Template
}

func New() *Renderer {
	t, err := template.New("").ParseFS(FS, "*.tmpl")
	if err != nil {
		panic(fmt.Errorf("templates.New: parse: %w", err))
	}
	return &Renderer{tmpl: t}
}

// Render рендерит шаблон с именем name (например, "car_card.tmpl") в data.
func (r *Renderer) Render(name string, data any) (string, error) {
	var buf bytes.Buffer
	if err := r.tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		return "", fmt.Errorf("templates.Render(%s): %w", name, err)
	}
	return buf.String(), nil
}
