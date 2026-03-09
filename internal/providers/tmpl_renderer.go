package providers

import (
	"bytes"
	"fmt"
	"text/template"
)

// RenderTemplate parses and executes the given template file from the embedded FS.
// It expects the template to define's alert block
// Example:
//
//	{{ define "alert" }} Alert {{ .URL }}{{ end }}
//
// Returns (payload, error).
func RenderTemplate(templateFile string, data any) (string, error) {
	tmpl, err := template.ParseFS(FS, "templates/"+templateFile)
	if err != nil {
		return "", fmt.Errorf("parse template %s: %w", templateFile, err)
	}

	var payloadBuf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&payloadBuf, "alert", data); err != nil {
		return "", fmt.Errorf("execute payload: %w", err)
	}

	return payloadBuf.String(), nil
}
