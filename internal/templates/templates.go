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

func getTemplate(layout, name string) (*template.Template, error) {
	cacheKey := layout + ":" + name
	cacheMu.RLock()
	t, ok := cache[cacheKey]
	cacheMu.RUnlock()
	if ok {
		return t, nil
	}

	t, err := template.ParseFS(templateFS, layout, name)
	if err != nil {
		return nil, err
	}

	cacheMu.Lock()
	cache[cacheKey] = t
	cacheMu.Unlock()
	return t, nil
}

// Render executes the named template with the main layout and returns HTML.
func Render(name string, data Data) (string, error) {
	t, err := getTemplate("layout.html", name)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// RenderAuth executes the named template with the auth layout and returns HTML.
// Use this for standalone auth pages (login, register) without sidebar/navigation.
func RenderAuth(name string, data Data) (string, error) {
	t, err := getTemplate("layout_auth.html", name)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout_auth", data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// RenderApp executes the named template with the app layout (sidebar) and returns HTML.
// Use this for authenticated pages that need the full app chrome.
func RenderApp(name string, data Data) (string, error) {
	t, err := getTemplate("layout_app.html", name)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout_app", data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
