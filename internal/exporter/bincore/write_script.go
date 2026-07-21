package bincore

import (
	"embed"
	"io"
	"text/template"
)

//go:embed assets/template
var templateFS embed.FS

type ScriptSpec struct {
	ContID      string
	BinPath     string
	ExtraFlags  string
	ToolboxPath string
	Sudo        bool
}

func WriteScript(param ScriptSpec, out io.Writer) error {
	tmpl, err := template.ParseFS(templateFS, "assets/template")
	if err != nil {
		return err
	}

	if err = tmpl.Execute(out, param); err != nil {
		return err
	}

	return nil
}
