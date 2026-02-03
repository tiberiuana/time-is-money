package templates

import (
	"bytes"
	"embed"
	"html/template"
)

//go:embed *.html
var templateFS embed.FS

// Data is a convenience alias for template data.
type Data = map[string]any

var templates *template.Template

func init() {
	templates = template.Must(template.ParseFS(templateFS, "*.html"))
}

// Render executes the named template with the given data and returns HTML.
func Render(name string, data Data) (string, error) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
