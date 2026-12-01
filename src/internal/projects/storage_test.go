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
	if e = s.SaveVersion(p.ID, Snapshot(p)); e != nil {
		t.Fatal(e)
	}
	v, e := s.GetVersion(p.ID, 1)
	if e != nil || v.HTML != p.HTML || v.Name != p.Name {
		t.Fatalf("GetVersion: %#v %v", v, e)
	}
	if e = s.Delete(p.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(s.path(p.ID)); !os.IsNotExist(e) {
		t.Fatal("arquivo não removido")
	}
	if _, e = os.Stat(s.versionsPath(p.ID)); !os.IsNotExist(e) {
		t.Fatal("histórico não removido")
	}
}
