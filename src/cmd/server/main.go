package main

import (
	"github.com/TechMiltonDev/Cineation/src/internal/ai"
	"github.com/TechMiltonDev/Cineation/src/internal/opencode"
	"github.com/TechMiltonDev/Cineation/src/internal/projects"
	appserver "github.com/TechMiltonDev/Cineation/src/internal/server"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	root := env("DATA_DIR", "./data")
	store, err := projects.NewStore(filepath.Join(root, "projects"))
	if err != nil {
		log.Fatal(err)
	}
	baseURL := env("AI_BASE_URL", "http://localhost:3001/v1")
	apiKey := os.Getenv("AI_API_KEY")
	var generator appserver.Generator
	switch strings.ToLower(env("AI_ENGINE", "direct")) {
	case "opencode":
		generator = opencode.New(env("OPENCODE_BIN", "opencode"), baseURL, apiKey, env("OPENCODE_MODEL_ID", "auto:smart"))
	case "direct":
		fallbackRaw := env("AI_FALLBACK_MODELS", strings.Join(ai.DefaultFallbackModels, ","))
		generator = ai.NewClient(baseURL, apiKey, env("AI_MODEL", "auto:smart"), ai.ParseModelList(fallbackRaw)...)
	default:
		log.Fatalf("AI_ENGINE inválido: use direct ou opencode")
	}
	var advisor appserver.ErrorAdvisor
	if strings.ToLower(env("ERROR_AGENT", "auto")) != "off" {
		diagnostic := opencode.New(env("OPENCODE_BIN", "opencode"), baseURL, apiKey, env("ERROR_AGENT_MODEL_ID", "auto:fast"))
		if diagnostic.Configured() {
			advisor = diagnostic
			log.Printf("diagnóstico de falhas via OpenCode ativado")
		}
	}
	handler := appserver.New(store, generator, advisor)
	addr := env("ADDR", ":3000")
	srv := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 10 * time.Minute, IdleTimeout: 60 * time.Second}
	log.Printf("Cineation disponível em http://localhost%s", addr)
	log.Fatal(srv.ListenAndServe())
}
func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
