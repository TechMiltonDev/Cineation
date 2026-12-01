package server

import (
	"encoding/json"
	"github.com/TechMiltonDev/Cineation/src/internal/ai"
	"github.com/TechMiltonDev/Cineation/src/internal/projects"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	s, e := projects.NewStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	h := New(s, ai.NewClient("", "", ""))
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/api/health", nil))
	if r.Code != 200 {
		t.Fatalf("status %d", r.Code)
	}
}

func TestCreateVersionCheckpoint(t *testing.T) {
	s, err := projects.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := &projects.Project{Name: "Checkpoint", HTML: "<!doctype html><html><body>current</body></html>"}
	if err = s.Save(p); err != nil {
		t.Fatal(err)
	}
	h := New(s, ai.NewClient("", "", ""))
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/api/projects/"+p.ID+"/versions", strings.NewReader("{}")))
	if r.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", r.Code, r.Body.String())
	}
	var updated projects.Project
	if err = json.Unmarshal(r.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Version != 2 {
		t.Fatalf("expected version 2, got %d", updated.Version)
	}
	v, err := s.GetVersion(p.ID, 1)
	if err != nil || v.HTML != p.HTML {
		t.Fatalf("checkpoint missing: %#v %v", v, err)
	}
}

func TestRestoreVersionPreservesCurrentState(t *testing.T) {
	s, err := projects.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := &projects.Project{Name: "Current", HTML: "<!doctype html><html><body>current</body></html>"}
	if err = s.Save(p); err != nil {
		t.Fatal(err)
	}
	p.Version = 2
	if err = s.Save(p); err != nil {
		t.Fatal(err)
	}
	old := projects.Version{Version: 1, Name: "Older", HTML: "<!doctype html><html><body>older</body></html>", Summary: "Previous cut", CreatedAt: time.Now().UTC()}
	if err = s.SaveVersion(p.ID, old); err != nil {
		t.Fatal(err)
	}
	h := New(s, ai.NewClient("", "", ""))
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/api/projects/"+p.ID+"/versions/1/restore", strings.NewReader("{}")))
	if r.Code != http.StatusOK {
		t.Fatalf("status %d: %s", r.Code, r.Body.String())
	}
	var restored projects.Project
	if err = json.Unmarshal(r.Body.Bytes(), &restored); err != nil {
		t.Fatal(err)
	}
	if restored.HTML != old.HTML || restored.Name != old.Name || restored.Version != 3 {
		t.Fatalf("unexpected restored project: %#v", restored)
	}
	savedCurrent, err := s.GetVersion(p.ID, 2)
	if err != nil || !strings.Contains(savedCurrent.HTML, "current") {
		t.Fatalf("current state was not preserved: %#v %v", savedCurrent, err)
	}
}
