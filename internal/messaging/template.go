package messaging

import (
	"strings"
)


// RenderTemplate replaces placeholders in the template string
func RenderTemplate(tpl string, vars map[string]string) string {
	out := tpl
	for k,  v := range vars {
		out = strings.ReplaceAll(out, "{{"+k+"}}", v) 
	}
	return out
}