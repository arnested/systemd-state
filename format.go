package main

import (
	"encoding/json"
	"fmt"
	htmlTemplate "html/template"
	"io"
	textTemplate "text/template"
)

// StateFormat is the data to format in the response.
type StateFormat struct {
	Label string `json:"label"`
	State string `json:"state"`
}

const htmlBody = `<!DOCTYPE html>
<html>
	<head>
		<title>{{.Label}}: {{.State}}</title>
	</head>
	<body>
		<h2>{{.Label}}</h2>
		<h1 style="text-transform: capitalize;">{{.State}}<h1>
	</body>
</html>`

const textBody = `{{.Label}}: {{.State}}`

func writeBody(out io.Writer, contentType string, stateFormat StateFormat) error {
	switch contentType {
	case "text/plain":
		return writeTextBody(out, stateFormat)

	case "application/json":
		return writeJSONBody(out, stateFormat)

	default:
		return writeHTMLBody(out, stateFormat)
	}
}

func writeHTMLBody(out io.Writer, stateFormat StateFormat) error {
	tpl := htmlTemplate.Must(htmlTemplate.New("systemd-state").Parse(htmlBody))

	err := tpl.Execute(out, stateFormat)
	if err != nil {
		return fmt.Errorf("write HTML body: %w", err)
	}

	return nil
}

func writeTextBody(out io.Writer, stateFormat StateFormat) error {
	tpl := textTemplate.Must(textTemplate.New("systemd-state").Parse(textBody))

	err := tpl.Execute(out, stateFormat)
	if err != nil {
		return fmt.Errorf("write text body: %w", err)
	}

	return nil
}

func writeJSONBody(out io.Writer, stateFormat StateFormat) error {
	err := json.NewEncoder(out).Encode(stateFormat)
	if err != nil {
		return fmt.Errorf("write JSON body: %w", err)
	}

	return nil
}
