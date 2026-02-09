package templates

import (
	"bytes"
	"context"

	"github.com/a-h/templ"
)

// Render renders a templ component to a string.
func Render(component templ.Component) (string, error) {
	var buf bytes.Buffer
	if err := component.Render(context.Background(), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}
