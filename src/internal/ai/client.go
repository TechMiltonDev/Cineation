package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DefaultFallbackModels is an ordered, best-effort fallback chain. The order is
// a practical capability preference for audiovisual/code generation, not a
// benchmark claim. FreeLLMAPI may only serve models for which provider keys are
// configured in its own dashboard.
var DefaultFallbackModels = []string{"auto:fast"}

type Client struct {
	base   string
	key    string
	models []string
	http   *http.Client
}

type ScriptRequest struct {
	Mode     string  `json:"mode"`
	Topic    string  `json:"topic"`
	Duration float64 `json:"duration"`
	Visual   string  `json:"visual"`
}

type Script struct {
	Title      string        `json:"title"`
	Concept    string        `json:"concept"`
	Audience   string        `json:"audience"`
	Style      string        `json:"style"`
	Palette    []string      `json:"palette"`
	Format     string        `json:"format"`
	Narration  string        `json:"narration"`
	Scenes     []ScriptScene `json:"scenes"`
	Audio      string        `json:"audio"`
	Ending     string        `json:"ending"`
	Production []string      `json:"production_notes"`
}

type ScriptScene struct {
	Number       int      `json:"number"`
	Start        float64  `json:"start_seconds"`
	End          float64  `json:"end_seconds"`
	Purpose      string   `json:"purpose"`
	Visual       string   `json:"visual_description"`
	Action       string   `json:"animation_and_action"`
	Camera       string   `json:"camera"`
	Narration    string   `json:"narration"`
	OnScreenText string   `json:"on_screen_text"`
	Transition   string   `json:"transition_to_next"`
	Sound        string   `json:"sound_design"`
	Assets       []string `json:"assets"`
}

type Result struct {
	HTML             string `json:"html"`
	Summary          string `json:"summary"`
	Name             string `json:"name"`
	Model            string `json:"-"`
	Provider         string `json:"-"`
	FallbackAttempts string `json:"-"`
}

// NewClient creates an OpenAI-compatible client. The first model is attempted
// first; remaining models are tried only when the current model is unavailable,
// rate-limited, or returns an unusable response.
func NewClient(base, key, model string, fallbacks ...string) *Client {
	if base == "" {
		base = "http://localhost:3001/v1" // FreeLLMAPI local gateway
	}
	if model == "" {
		model = "auto:smart"
	}
	models := make([]string, 0, 1+len(fallbacks))
	seen := map[string]bool{}
	for _, candidate := range append([]string{model}, fallbacks...) {
		candidate = strings.TrimSpace(candidate)
		if candidate != "" && !seen[candidate] {
			models = append(models, candidate)
			seen[candidate] = true
		}
	}
	return &Client{
		base:   strings.TrimRight(base, "/"),
		key:    strings.TrimSpace(key),
		models: models,
		http:   &http.Client{Timeout: 4 * time.Minute},
	}
}

// PlanScript creates a detailed, explicit production script before any HTML is generated.
func (c *Client) PlanScript(ctx context.Context, req ScriptRequest, sessionID ...string) (Script, error) {
	if c.key == "" {
		return Script{}, errors.New("configure AI_API_KEY no ambiente do servidor")
	}
	if req.Mode != "topic" && req.Mode != "surprise" {
		return Script{}, errors.New("modo de roteiro inválido")
	}
	if req.Mode == "topic" && strings.TrimSpace(req.Topic) == "" {
		return Script{}, errors.New("informe o tema do vídeo")
	}
	if req.Duration < 3 || req.Duration > 300 {
		return Script{}, errors.New("duração deve ficar entre 3 e 300 segundos")
	}
	visual := req.Visual
	if visual == "" {
		visual = "auto"
	}
	system := `Você é roteirista audiovisual, diretor criativo e designer instrucional. Sua tarefa é criar um roteiro de produção extremamente claro e detalhado para outro modelo de IA que pode ter capacidade limitada. Não escreva HTML, CSS ou código. Transforme a ideia em instruções concretas, sem ambiguidades e executáveis. Descreva cada cena com composição, elementos, posições relativas, cores, escala, profundidade, movimentos com início e fim, câmera, ritmo, narração, texto na tela, transição e som. Evite frases vagas como "faça algo bonito". Divida toda a duração em cenas contínuas, sem lacunas ou sobreposições, com tempos precisos. O roteiro deve ser visualmente coerente e viável em HTML/CSS/JS, escolhendo 2D, 3D ou híbrido conforme a necessidade. Se o modo for surpresa, escolha por conta própria um tema interessante, específico e visualmente rico, sem pedir esclarecimentos. Retorne somente JSON válido com os campos title, concept, audience, style, palette (array), format, narration, scenes (array), audio, ending e production_notes (array). Cada cena deve ter number, start_seconds, end_seconds, purpose, visual_description, animation_and_action, camera, narration, on_screen_text, transition_to_next, sound_design e assets (array).`
	user := map[string]any{"mode": req.Mode, "topic": strings.TrimSpace(req.Topic), "duration_seconds": req.Duration, "visual_preference": visual, "instruction": "Crie um roteiro completo, com quantidade de cenas adequada à duração. Seja específico o suficiente para que um modelo mais simples consiga implementar sem inventar decisões importantes."}
	if req.Mode == "surprise" {
		user["topic"] = "Escolha 100% do zero: escolha tema, ângulo, narrativa, estilo visual e estrutura."
	}
	userJSON, _ := json.Marshal(user)
	var lastErr error
	var attemptErrors []error
	for _, model := range c.models {
		var script Script
		err := c.requestJSON(ctx, model, system, string(userJSON), &script, sessionID...)
		if err == nil {
			err = validateScript(script, req.Duration)
			if err == nil {
				return script, nil
			}
		}
		lastErr = fmt.Errorf("modelo %s: %w", model, err)
		attemptErrors = append(attemptErrors, lastErr)
		if !shouldFallback(err) {
			return Script{}, lastErr
		}
	}
	if len(attemptErrors) > 1 {
		lastErr = errors.Join(attemptErrors...)
	}
	return Script{}, fmt.Errorf("não foi possível criar o roteiro: %w", lastErr)
}

func validateScript(script Script, duration float64) error {
	if strings.TrimSpace(script.Title) == "" || len(script.Scenes) == 0 {
		return errors.New("roteiro sem título ou cenas")
	}
	if len(script.Scenes) > 80 {
		return errors.New("roteiro excedeu o limite de 80 cenas")
	}
	previousEnd := 0.0
	for i, scene := range script.Scenes {
		if scene.Number != i+1 {
			return fmt.Errorf("numeração inválida na cena %d", i+1)
		}
		if scene.Start < 0 || scene.End <= scene.Start {
			return fmt.Errorf("intervalo inválido na cena %d", i+1)
		}
		if i == 0 && scene.Start > 0.15 {
			return errors.New("roteiro deixa um intervalo vazio no início")
		}
		if i > 0 && scene.Start > previousEnd+0.15 {
			return fmt.Errorf("há um intervalo sem cena antes da cena %d", scene.Number)
		}
		if i > 0 && scene.Start < previousEnd-0.15 {
			return fmt.Errorf("as cenas %d e %d se sobrepõem", i, scene.Number)
		}
		if strings.TrimSpace(scene.Visual) == "" || strings.TrimSpace(scene.Action) == "" {
			return fmt.Errorf("cena %d sem descrição visual ou ação", scene.Number)
		}
		previousEnd = scene.End
	}
	if previousEnd < duration-0.5 || previousEnd > duration+0.5 {
		return fmt.Errorf("o roteiro termina em %.1fs, mas a duração solicitada é %.1fs", previousEnd, duration)
	}
	return nil
}

func (c *Client) requestJSON(ctx context.Context, model, system, user string, target any, sessionID ...string) error {
	payload := map[string]any{"model": model, "temperature": 0.65, "response_format": map[string]string{"type": "json_object"}, "messages": []map[string]string{{"role": "system", "content": system}, {"role": "user", "content": user}}}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.key)
	if len(sessionID) > 0 && strings.TrimSpace(sessionID[0]) != "" {
		req.Header.Set("X-Session-Id", sessionID[0]+"-script")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return newHTTPStatusError(resp.StatusCode, resp.Header.Get("Retry-After"), truncate(string(data), 4000))
	}
	var env struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err = json.Unmarshal(data, &env); err != nil {
		return err
	}
	if len(env.Choices) == 0 {
		return errors.New("API não retornou choices")
	}
	content := stripJSONFence(env.Choices[0].Message.Content)
	if err = json.Unmarshal([]byte(content), target); err != nil {
		return fmt.Errorf("JSON de saída inválido: %w", err)
	}
	return nil
}

func (c *Client) Generate(ctx context.Context, prompt, existing string, sessionID ...string) (Result, error) {
	if c.key == "" {
		return Result{}, errors.New("configure AI_API_KEY no ambiente do servidor")
	}
	if len(c.models) == 0 {
		return Result{}, errors.New("nenhum modelo de IA configurado")
	}

	system := `Você é diretora criativa e engenheira audiovisual de um estúdio UNIVERSAL. O tema Human Battery é apenas demonstração; crie sobre qualquer assunto. Produza um documento HTML completo, autocontido quando possível, com CSS e JavaScript. Escolha livremente 2D, 3D ou híbrido conforme o pedido; não dependa de uma biblioteca fixa. O código será executado em iframe sandbox sem acesso à origem do servidor. Prefira animações determinísticas baseadas em tempo, resize responsivo e desempenho razoável. Não use APIs de rede nem tente acessar o parent. Para exportação, prefira canvas quando isso fizer sentido. Quando o pedido contiver um ROTEIRO JSON, trate-o como especificação obrigatória: implemente as cenas na ordem e nos tempos indicados, incluindo ações, câmera, narração, textos e transições; não substitua a narrativa nem omita cenas. Responda exclusivamente com um objeto JSON válido contendo exatamente os campos html, summary e name. html deve conter o documento HTML completo; summary e name devem ser strings. Não use cercas Markdown nem texto fora do JSON.`
	user := prompt
	if existing != "" {
		user = "Modifique incrementalmente o projeto existente. Preserve tudo que não foi solicitado e devolva o HTML completo atualizado. Faça somente as mudanças necessárias.\nPEDIDO: " + prompt + "\nHTML ATUAL:\n" + existing
	}

	var lastErr error
	var attemptErrors []error
	for _, model := range c.models {
		result, err := c.generateWithModel(ctx, model, system, user, sessionID...)
		if err == nil {
			return result, nil
		}
		lastErr = fmt.Errorf("modelo %s: %w", model, err)
		attemptErrors = append(attemptErrors, lastErr)
		if !shouldFallback(err) {
			return Result{}, lastErr
		}
	}
	if len(attemptErrors) > 1 {
		lastErr = errors.Join(attemptErrors...)
	}
	return Result{}, fmt.Errorf("todos os modelos configurados falharam: %w", lastErr)
}

func (c *Client) generateWithModel(ctx context.Context, model, system, user string, sessionID ...string) (Result, error) {
	payload := map[string]any{
		"model":           model,
		"temperature":     0.5,
		"response_format": map[string]string{"type": "json_object"},
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Result{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.key)
	// FreeLLMAPI uses this hint to prefer stronger models for code-generation tasks.
	req.Header.Set("X-FreeLLM-Task-Type", "code")
	if len(sessionID) > 0 && strings.TrimSpace(sessionID[0]) != "" {
		req.Header.Set("X-Session-Id", sessionID[0])
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return Result{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Result{}, newHTTPStatusError(resp.StatusCode, resp.Header.Get("Retry-After"), truncate(string(responseBody), 4000))
	}

	var envelope struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(responseBody, &envelope); err != nil {
		return Result{}, fmt.Errorf("resposta da API não é JSON OpenAI-compatible: %w", err)
	}
	if len(envelope.Choices) == 0 {
		return Result{}, errors.New("API não retornou choices")
	}

	content := strings.TrimSpace(envelope.Choices[0].Message.Content)
	content = stripJSONFence(content)
	var result Result
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return Result{}, fmt.Errorf("resposta do modelo não contém JSON válido: %w", err)
	}
	if strings.TrimSpace(result.HTML) == "" {
		return Result{}, errors.New("JSON retornado não contém o campo html preenchido")
	}
	result.Model = model
	result.Provider = resp.Header.Get("X-Routed-Via")
	result.FallbackAttempts = resp.Header.Get("X-Fallback-Attempts")
	if result.FallbackAttempts == "" {
		result.FallbackAttempts = resp.Header.Get("X-Fallback-Trail")
	}
	return result, nil
}

type httpStatusError struct {
	status     int
	retryAfter string
	body       string // retained only for classification; never returned to the UI
	kind       string
}

func newHTTPStatusError(status int, retryAfter, body string) *httpStatusError {
	lower := strings.ToLower(body)
	kind := "api"
	if strings.Contains(lower, "needs your consent") ||
		(strings.Contains(lower, "consent") && (strings.Contains(lower, "provider") || strings.Contains(lower, "provedor"))) {
		kind = "provider_consent"
	} else if status == http.StatusUnauthorized || status == http.StatusForbidden {
		kind = "authorization"
	} else if status == http.StatusTooManyRequests {
		kind = "rate_limit"
	}
	return &httpStatusError{status: status, retryAfter: strings.TrimSpace(retryAfter), body: body, kind: kind}
}

func (e *httpStatusError) Error() string {
	switch e.kind {
	case "provider_consent":
		message := "o roteador de IA encontrou provedores que exigem consentimento e não conseguiu concluir a solicitação"
		if delay := RetryDelay(e.retryAfter); delay > 0 {
			message += fmt.Sprintf("; tente novamente em aproximadamente %ds", int(delay.Seconds()))
		}
		return message + ". Autorize os provedores solicitados no painel do roteador ou escolha um modelo de outro provedor habilitado."
	case "authorization":
		return fmt.Sprintf("o serviço de IA recusou a autenticação ou o acesso (HTTP %d); confira a chave unificada e as permissões do provedor", e.status)
	case "rate_limit":
		message := "os modelos disponíveis atingiram o limite de requisições (HTTP 429)"
		if delay := RetryDelay(e.retryAfter); delay > 0 {
			message += fmt.Sprintf("; aguarde aproximadamente %ds", int(delay.Seconds()))
		}
		return message + " antes de tentar novamente"
	default:
		return fmt.Sprintf("serviço de IA retornou HTTP %d; tente outro modelo ou confira o painel do gateway", e.status)
	}
}

func shouldFallback(err error) bool {
	var statusErr *httpStatusError
	if errors.As(err, &statusErr) {
		// Consent is specific to routed providers. The next configured model may
		// use a different provider, so keep the fallback chain moving.
		if statusErr.kind == "provider_consent" || statusErr.kind == "rate_limit" {
			return true
		}
		return statusErr.status == http.StatusRequestTimeout || statusErr.status == http.StatusBadRequest || statusErr.status == http.StatusNotFound || statusErr.status >= 500
	}
	return true
}

func stripJSONFence(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		}
		if i := strings.LastIndex(s, "```"); i >= 0 {
			s = s[:i]
		}
	}
	return strings.TrimSpace(s)
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func (c *Client) Configured() bool { return c.key != "" && len(c.models) > 0 }

func (c *Client) ModelChain() []string { return append([]string(nil), c.models...) }

// ParseModelList reads a comma- or semicolon-separated fallback list.
func ParseModelList(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ';' || r == '\n' })
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

// RetryDelay parses a numeric Retry-After value for user-facing cooldown guidance.
func RetryDelay(value string) time.Duration {
	seconds, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || seconds < 0 {
		return 0
	}
	if seconds > 86400 {
		seconds = 86400
	}
	return time.Duration(seconds) * time.Second
}
