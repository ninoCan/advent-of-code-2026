// Package templates embeds the skeleton files used to scaffold a new day.
package templates

import "embed"

// FS holds every *.tmpl file. The output name is the template name without
// the ".tmpl" suffix (e.g. main_test.go.tmpl -> main_test.go).
//
//go:embed *.tmpl
var FS embed.FS
