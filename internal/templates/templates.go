package templates

import (
	"bytes"
	"embed"
	"html/template"
	"sync"
)

//go:embed *.html
var templateFS embed.FS

// Data is a convenience alias for template data.
type Data = map[string]any

var (
	cache   = make(map[string]*template.Template)
	cacheMu sync.RWMutex
)

func getTemplate(name string) (*template.Template, error) {
	cacheMu.RLock()
	t, ok := cache[name]
	cacheMu.RUnlock()
	if ok {
		return t, nil
	}

	t, err := template.ParseFS(templateFS, "layout.html", name)
	if err != nil {
		return nil, err
	}

	cacheMu.Lock()
	cache[name] = t
	cacheMu.Unlock()
	return t, nil
}

// Render executes the named template with the given data and returns HTML.
func Render(name string, data Data) (string, error) {
	t, err := getTemplate(name)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
