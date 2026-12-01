package projects

import (
	"os"
	"testing"
)

func TestStoreSaveGetListDelete(t *testing.T) {
	s, e := NewStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	p := &Project{Name: "teste", HTML: "<!doctype html><html></html>"}
	if e = s.Save(p); e != nil {
		t.Fatal(e)
	}
	got, e := s.Get(p.ID)
	if e != nil || got.Name != "teste" {
		t.Fatalf("Get: %#v %v", got, e)
	}
	list, e := s.List()
	if e != nil || len(list) != 1 {
		t.Fatalf("List: %v %v", list, e)
	}
	if e = s.Delete(p.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(s.path(p.ID)); !os.IsNotExist(e) {
		t.Fatal("arquivo não removido")
	}
}
