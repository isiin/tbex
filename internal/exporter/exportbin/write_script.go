package exportbin

import (
	"embed"
	"io"
	"text/template"
)

//go:embed assets/template
var templateFS embed.FS

func writeScript(param Param, out io.Writer) error {

	tmpl, err := template.ParseFS(templateFS, "assets/template")
	if err != nil {
		return err
	}

	if err := tmpl.Execute(out, param); err != nil {
		return err
	}

	return nil
}
