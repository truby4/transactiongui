package main

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
)

//go:embed templates/*.gohtml
var templateFiles embed.FS
var ts = template.Must(template.New("").Funcs(templateFuncs).ParseFS(templateFiles, "templates/*.gohtml"))

func (a *App) RenderApp() string {
	return a.renderTemplate()
}

func (a *App) renderTemplate() string {
	var buf bytes.Buffer

	if a.TableView != nil && len(a.Transactions) > 0 {
		a.FilteredTransactions = a.filterTransactions()
	}

	if err := ts.ExecuteTemplate(&buf, "base", a); err != nil {
		return fmt.Sprintf(`<p>Could not render App: %s</p>`, err.Error())
	}

	return buf.String()
}
