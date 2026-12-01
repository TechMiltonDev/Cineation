package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestGenerateFallsBackAfterRateLimit(t *testing.T) {
	var attempted []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		attempted = append(attempted, req.Model)
		if r.Header.Get("X-FreeLLM-Task-Type") != "code" {
			t.Errorf("missing task hint")
		}
		if r.Header.Get("X-Session-Id") != "project-123" {
			t.Errorf("missing session id")
		}
		if req.Model == "primary" {
			w.Header().Set("Retry-After", "2")
			http.Error(w, `{"error":"limited"}`, http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Routed-Via", "test-provider/test-model")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"html\":\"<!doctype html><html><body>ok</body></html>\",\"summary\":\"ok\",\"name\":\"Teste\"}"}}]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "secret", "primary", "secondary")
	result, err := client.Generate(context.Background(), "crie um vídeo", "", "project-123")
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != "Teste" || result.Model != "secondary" || result.Provider != "test-provider/test-model" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if !reflect.DeepEqual(attempted, []string{"primary", "secondary"}) {
		t.Fatalf("attempted %v", attempted)
	}
}

func TestGenerateFallsBackOnInvalidModelJSON(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"not json"}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"html\":\"<html></html>\",\"summary\":\"s\",\"name\":\"n\"}"}}]}`))
	}))
	defer server.Close()
	client := NewClient(server.URL, "secret", "bad-json", "valid-json")
	if _, err := client.Generate(context.Background(), "prompt", ""); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 calls, got %d", calls)
	}
}

func TestParseModelList(t *testing.T) {
	got := ParseModelList("a; b,\nc")
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestPlanScriptReturnsDetailedStoryboard(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if len(req.Messages) != 2 || !strings.Contains(req.Messages[0].Content, "modelo de IA que pode ter capacidade limitada") {
			t.Fatal("missing detailed-script instruction")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"title\":\"Oceano\",\"concept\":\"Uma viagem\",\"scenes\":[{\"number\":1,\"start_seconds\":0,\"end_seconds\":15,\"visual_description\":\"Plano geral do oceano\",\"animation_and_action\":\"A câmera aproxima lentamente\"},{\"number\":2,\"start_seconds\":15,\"end_seconds\":30,\"visual_description\":\"Peixes atravessam a tela\",\"animation_and_action\":\"Os peixes nadam da esquerda para a direita\"}] }"}}]}`))
	}))
	defer server.Close()
	client := NewClient(server.URL, "secret", "planner")
	script, err := client.PlanScript(context.Background(), ScriptRequest{Mode: "topic", Topic: "O oceano", Duration: 30, Visual: "auto"})
	if err != nil {
		t.Fatal(err)
	}
	if script.Title != "Oceano" || len(script.Scenes) != 2 {
		t.Fatalf("unexpected script: %#v", script)
	}
}

func TestValidateScriptRejectsTimelineGap(t *testing.T) {
	script := Script{Title: "Teste", Scenes: []ScriptScene{
		{Number: 1, Start: 0, End: 10, Visual: "Cena 1", Action: "Movimento"},
		{Number: 2, Start: 12, End: 30, Visual: "Cena 2", Action: "Movimento"},
	}}
	if err := validateScript(script, 30); err == nil {
		t.Fatal("expected timeline gap to be rejected")
	}
}
