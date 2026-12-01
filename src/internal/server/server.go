package server

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/TechMiltonDev/Cineation/src/internal/ai"
	"github.com/TechMiltonDev/Cineation/src/internal/projects"
	"github.com/TechMiltonDev/Cineation/src/internal/validation"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Generator interface {
	PlanScript(context.Context, ai.ScriptRequest, ...string) (ai.Script, error)
	Generate(context.Context, string, string, ...string) (ai.Result, error)
	Configured() bool
	ModelChain() []string
}

type Handler struct {
	store *projects.Store
	ai    Generator
	mux   *http.ServeMux
}

func New(s *projects.Store, c Generator) http.Handler {
	h := &Handler{s, c, http.NewServeMux()}
	h.routes()
	return security(h.mux)
}
func (h *Handler) routes() {
	h.mux.HandleFunc("/api/health", h.health)
	h.mux.HandleFunc("/api/projects", h.projects)
	h.mux.HandleFunc("/api/projects/", h.project)
	h.mux.Handle("/", http.FileServer(http.FS(publicFS())))
}
func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	jsonOut(w, 200, map[string]any{"ok": true, "providerConfigured": h.ai.Configured(), "modelChain": h.ai.ModelChain()})
}
func (h *Handler) projects(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		ps, e := h.store.List()
		if e != nil {
			fail(w, 500, e)
			return
		}
		jsonOut(w, 200, ps)
	case http.MethodPost:
		var p projects.Project
		if !decode(w, r, &p) {
			return
		}
		p.Name = clean(p.Name)
		if p.Name == "" {
			p.Name = "Projeto sem título"
		}
		if e := h.store.Save(&p); e != nil {
			fail(w, 500, e)
			return
		}
		jsonOut(w, 201, p)
	default:
		w.WriteHeader(405)
	}
}
func (h *Handler) project(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/projects/"), "/")
	parts := strings.Split(path, "/")
	id := parts[0]
	if len(parts) == 2 && parts[1] == "versions" {
		switch r.Method {
		case http.MethodGet:
			vs, e := h.store.Versions(id)
			if e != nil {
				fail(w, 404, e)
				return
			}
			jsonOut(w, 200, vs)
		case http.MethodPost:
			p, e := h.store.Get(id)
			if e != nil {
				fail(w, 404, e)
				return
			}
			if p.HTML == "" {
				fail(w, 400, errors.New("gere um vídeo antes de criar uma versão"))
				return
			}
			if e = h.store.SaveVersion(id, projects.Snapshot(p)); e != nil {
				fail(w, 500, e)
				return
			}
			p.Version++
			if e = h.store.Save(p); e != nil {
				fail(w, 500, e)
				return
			}
			jsonOut(w, 201, p)
		default:
			w.WriteHeader(405)
		}
		return
	}
	if len(parts) == 4 && parts[1] == "versions" && parts[3] == "restore" {
		if r.Method != http.MethodPost {
			w.WriteHeader(405)
			return
		}
		n, e := strconv.Atoi(parts[2])
		if e != nil || n < 1 {
			fail(w, 400, errors.New("versão inválida"))
			return
		}
		h.restoreVersion(w, id, n)
		return
	}
	if len(parts) == 2 && parts[1] == "script" {
		if r.Method != http.MethodPost {
			w.WriteHeader(405)
			return
		}
		h.createScript(w, r, id)
		return
	}
	if len(parts) == 2 && parts[1] == "generate" {
		if r.Method != http.MethodPost {
			w.WriteHeader(405)
			return
		}
		h.generate(w, r, id)
		return
	}
	switch r.Method {
	case http.MethodGet:
		p, e := h.store.Get(id)
		if e != nil {
			fail(w, 404, e)
			return
		}
		jsonOut(w, 200, p)
	case http.MethodPut:
		var in projects.Project
		if !decode(w, r, &in) {
			return
		}
		old, e := h.store.Get(id)
		if e != nil {
			fail(w, 404, e)
			return
		}
		if in.HTML != "" && in.HTML != old.HTML {
			if e = validation.HTML(in.HTML); e != nil {
				fail(w, 400, e)
				return
			}
			if old.HTML != "" {
				if e = h.store.SaveVersion(id, projects.Snapshot(old)); e != nil {
					fail(w, 500, e)
					return
				}
				old.Version++
			}
			old.HTML = in.HTML
		}
		old.Name = clean(in.Name)
		if old.Name == "" {
			old.Name = "Projeto sem título"
		}
		old.Prompt, old.Summary = in.Prompt, in.Summary
		if in.Duration > 0 {
			old.Duration = in.Duration
		}
		if in.Width > 0 {
			old.Width = in.Width
		}
		if in.Height > 0 {
			old.Height = in.Height
		}
		if in.FPS > 0 {
			old.FPS = in.FPS
		}
		if e = h.store.Save(old); e != nil {
			fail(w, 500, e)
			return
		}
		jsonOut(w, 200, old)
	case http.MethodDelete:
		if e := h.store.Delete(id); e != nil {
			fail(w, 404, e)
			return
		}
		w.WriteHeader(204)
	default:
		w.WriteHeader(405)
	}
}
func (h *Handler) restoreVersion(w http.ResponseWriter, id string, version int) {
	p, e := h.store.Get(id)
	if e != nil {
		fail(w, 404, e)
		return
	}
	target, e := h.store.GetVersion(id, version)
	if e != nil {
		fail(w, 404, e)
		return
	}
	if p.HTML != "" {
		if e = h.store.SaveVersion(id, projects.Snapshot(p)); e != nil {
			fail(w, 500, e)
			return
		}
	}
	target.Apply(p)
	p.Version++
	if e = h.store.Save(p); e != nil {
		fail(w, 500, e)
		return
	}
	jsonOut(w, 200, p)
}
func (h *Handler) createScript(w http.ResponseWriter, r *http.Request, id string) {
	var in ai.ScriptRequest
	if !decode(w, r, &in) {
		return
	}
	if in.Duration == 0 {
		in.Duration = 30
	}
	p, err := h.store.Get(id)
	if err != nil {
		fail(w, 404, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	script, err := h.ai.PlanScript(ctx, in, "cineation-project-"+id)
	if err != nil {
		fail(w, 502, err)
		return
	}
	encoded, err := json.Marshal(script)
	if err != nil {
		fail(w, 500, err)
		return
	}
	p.Script, p.Prompt = string(encoded), in.Topic
	if err = h.store.Save(p); err != nil {
		fail(w, 500, err)
		return
	}
	jsonOut(w, 200, map[string]any{"script": script, "project": p})
}
func (h *Handler) generate(w http.ResponseWriter, r *http.Request, id string) {
	var in struct {
		Prompt string `json:"prompt"`
		Script string `json:"script"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Prompt = strings.TrimSpace(in.Prompt)
	if strings.TrimSpace(in.Script) != "" {
		in.Prompt = `Implemente fielmente o seguinte roteiro de produção. Ele é a fonte de verdade; não invente cenas nem altere a narrativa.
ROTEIRO JSON:
` + in.Script
	}
	if in.Prompt == "" {
		fail(w, 400, errors.New("descreva o vídeo"))
		return
	}
	p, e := h.store.Get(id)
	if e != nil {
		fail(w, 404, e)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Minute)
	defer cancel()
	result, e := h.ai.Generate(ctx, in.Prompt, p.HTML, "cineation-project-"+id)
	if e != nil {
		fail(w, 502, e)
		return
	}
	if e = validation.HTML(result.HTML); e != nil {
		fail(w, 502, e)
		return
	}
	if p.HTML != "" {
		if e = h.store.SaveVersion(id, projects.Snapshot(p)); e != nil {
			fail(w, 500, e)
			return
		}
		p.Version++
	}
	p.HTML = result.HTML
	if strings.TrimSpace(in.Script) != "" {
		p.Script = in.Script
	} else {
		p.Prompt = in.Prompt
	}
	p.Summary, p.LastModel, p.LastProvider, p.LastFallbackAttempts = result.Summary, result.Model, result.Provider, result.FallbackAttempts
	if result.Name != "" {
		p.Name = clean(result.Name)
	}
	if p.Duration == 0 {
		p.Duration = 30
	}
	if p.Width == 0 {
		p.Width = 1080
	}
	if p.Height == 0 {
		p.Height = 1920
	}
	if p.FPS == 0 {
		p.FPS = 30
	}
	if e = h.store.Save(p); e != nil {
		fail(w, 500, e)
		return
	}
	jsonOut(w, 200, p)
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		fail(w, 400, e)
		return false
	}
	if e := d.Decode(&struct{}{}); e != io.EOF {
		fail(w, 400, errors.New("JSON contém conteúdo extra"))
		return false
	}
	return true
}
func clean(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "/", ""), "\\", ""))
}
func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, e error) {
	jsonOut(w, status, map[string]string{"error": e.Error()})
}
