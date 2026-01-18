package templates

import (
	"embed"
	"html/template"
)

//go:embed html/*.html
var templateFiles embed.FS

// parseTemplates is a helper to parse embedded template files
func parseTemplates(filenames ...string) *template.Template {
	var paths []string
	for _, name := range filenames {
		paths = append(paths, "html/"+name)
	}
	return template.Must(template.ParseFS(templateFiles, paths...))
}
