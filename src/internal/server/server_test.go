package server

import (
	"github.com/TechMiltonDev/Cineation/src/internal/ai"
	"github.com/TechMiltonDev/Cineation/src/internal/projects"
	"net/http/httptest"
	"testing"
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
