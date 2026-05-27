package themes

import (
	"io"
	"text/template"

	"github.com/aubm/postmanerator/postman"
)

const (
	templateName  = ""
	mainThemeFile = "index.tpl"
)

type Renderer struct{}

func (r *Renderer) Render(w io.Writer, theme *Theme, collection postman.Collection) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *Renderer) getTemplateHelpers() template.FuncMap {
	_ = "STUB: not implemented"
	return *new(template.FuncMap)
}
