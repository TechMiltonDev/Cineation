package validation

import (
	"errors"
	"strings"
)

const MaxHTMLBytes = 5 << 20

func HTML(s string) error {
	if len(s) > MaxHTMLBytes {
		return errors.New("HTML excede o limite de 5 MB")
	}
	t := strings.TrimSpace(strings.ToLower(s))
	if !strings.HasPrefix(t, "<!doctype html") && !strings.HasPrefix(t, "<html") {
		return errors.New("a resposta não contém um documento HTML completo")
	}
	if !strings.Contains(t, "</html>") {
		return errors.New("documento HTML incompleto: fechamento </html> ausente")
	}
	return nil
}
