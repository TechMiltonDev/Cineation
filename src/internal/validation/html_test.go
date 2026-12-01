package validation

import "testing"

func TestHTML(t *testing.T) {
	for _, s := range []string{"<!doctype html><html></html>", "<html><body></body></html>"} {
		if e := HTML(s); e != nil {
			t.Fatal(e)
		}
	}
	for _, s := range []string{"", "<div>sem documento</div>", "<!doctype html><html>"} {
		if e := HTML(s); e == nil {
			t.Fatalf("esperava erro para %q", s)
		}
	}
}
