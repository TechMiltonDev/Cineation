# Cineation

> **Cineation** is an AI-powered video creation studio that turns an idea—or a blank slate—into a detailed production script and an animated, browser-rendered video.

<!--
Add a product demo here when available:
![Cineation demo](docs/assets/cineation-demo.gif)
Or replace the image with a hosted video link.
-->

## Download Cineation

**[Download the latest version](https://github.com/TechMiltonDev/Cineation/releases/latest)** · [View all versions and release notes](https://github.com/TechMiltonDev/Cineation/releases)

Prebuilt standalone executables are published for Windows, Linux, and macOS. Each release includes platform-specific archives and SHA-256 checksums. You do not need Go installed to run a downloaded release. See [`docs/INSTALLATION.md`](docs/INSTALLATION.md) for setup instructions and AI provider configuration.

New versions are published automatically whenever a `v*` version tag is pushed to the repository. See the [release workflow](.github/workflows/release.yml).
## Features

- **Script creation from a topic:** provide a subject and let the AI develop the narrative and production plan.
- **Start from scratch:** let the AI choose the topic, creative direction, and story.
- **Scene-by-scene planning:** generate a structured storyboard with timing, visual descriptions, motion, camera direction, narration, on-screen text, transitions, and sound notes.
- **AI-assisted video generation:** turn the approved production script into a complete HTML/CSS/JavaScript experience.
- **Browser preview:** preview generated scenes in an isolated iframe.
- **Browser export:** record supported Canvas-based output to WebM using browser media APIs.
- **Project history:** save projects and preserve previous HTML versions.
- **Flexible AI workflow:** use the direct FreeLLMAPI integration or optionally run generation through OpenCode.
- **Lightweight backend:** a Go server using the standard library; video rendering happens in the browser, not in the Go process.

## How it works

1. Choose a topic or ask Cineation to choose everything from scratch.
2. Cineation's script planner creates a detailed storyboard and validates its scene timing.
3. Review or edit the generated script.
4. Send the approved script to the HTML generation engine.
5. Preview the result in the browser and export supported Canvas animations to WebM.

The generated HTML is treated as untrusted content and previewed in a sandboxed iframe. Structural HTML validation does not guarantee that generated JavaScript is bug-free.

## Architecture

- **Go backend:** HTTP API, project storage, AI gateway communication, validation, and version management.
- **Script planner:** requests a structured production plan from the configured AI model.
- **HTML generation:** creates the animated video as HTML, CSS, and JavaScript.
- **Browser renderer:** displays and records the generated visual experience.
- **FreeLLMAPI:** OpenAI-compatible model gateway used by the direct mode and configured as the provider for OpenCode mode.
- **OpenCode (optional):** agent-based generation mode. It is an external CLI dependency and is not embedded in the Go binary.

## Project structure

```text
.
├── README.md
├── .gitignore
├── examples/
│   └── sample-storyboard.json
├── docs/
│   ├── AI_GUIDE.md
│   ├── ARCHITECTURE.md
│   ├── HTML_GENERATION.md
│   ├── LEGACY_GUIDE.md
│   ├── MODEL_ROUTING.md
│   ├── OPENCODE.md
│   └── SECURITY.md
└── src/
    ├── go.mod
    ├── cmd/
    │   └── server/
    │       └── main.go
    └── internal/
        ├── ai/             # FreeLLMAPI client and script planner
        ├── opencode/       # Optional OpenCode integration
        ├── projects/       # Project and version storage
        ├── server/         # HTTP API and embedded frontend
        │   └── public/     # HTML, CSS, and browser JavaScript
        └── validation/     # Generated HTML checks
```

## Requirements

- Go 1.22 or newer.
- A running FreeLLMAPI-compatible gateway and a valid API key.
- For OpenCode mode only: the OpenCode CLI installed and available on `PATH`.

No Node.js runtime or Node package installation is required by the Go backend.

## Run locally

### 1. Configure the AI gateway

Cineation expects an OpenAI-compatible API endpoint. The default URL is `http://localhost:3001/v1`.

### 2. Start in direct mode (recommended for a simple setup)

**Linux / macOS:**

```bash
cd src
export AI_ENGINE="direct"
export AI_BASE_URL="http://localhost:3001/v1"
export AI_API_KEY="your-freellmapi-key"
export AI_MODEL="auto:smart"
export AI_FALLBACK_MODELS="auto:fast"
go run ./cmd/server
```

**Windows PowerShell:**

```powershell
cd src
$env:AI_ENGINE = "direct"
$env:AI_BASE_URL = "http://localhost:3001/v1"
$env:AI_API_KEY = "your-freellmapi-key"
$env:AI_MODEL = "auto:smart"
$env:AI_FALLBACK_MODELS = "auto:fast"
go run ./cmd/server
```

Open [http://localhost:3000](http://localhost:3000).

### 3. Optional: run through OpenCode

Install the OpenCode CLI first, then configure Cineation:

**Linux / macOS:**

```bash
cd src
export AI_ENGINE="opencode"
export AI_BASE_URL="http://localhost:3001/v1"
export AI_API_KEY="your-freellmapi-key"
export OPENCODE_BIN="opencode"
export OPENCODE_MODEL_ID="auto:smart"
go run ./cmd/server
```

**Windows PowerShell:**

```powershell
cd src
$env:AI_ENGINE = "opencode"
$env:AI_BASE_URL = "http://localhost:3001/v1"
$env:AI_API_KEY = "your-freellmapi-key"
$env:OPENCODE_BIN = "opencode"
$env:OPENCODE_MODEL_ID = "auto:smart"
go run ./cmd/server
```

OpenCode mode starts the external `opencode run` process for implementation. It can require additional model calls and tokens compared with direct mode.

### 4. Build a standalone server binary

From the `src/` directory:

```bash
go build -o cineation ./cmd/server
```

On Windows:

```powershell
go build -o cineation.exe ./cmd/server
```

The frontend is embedded into the Go binary.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `ADDR` | `:3000` | HTTP listen address |
| `DATA_DIR` | `./data` | Local project and version storage |
| `AI_ENGINE` | `direct` | `direct` or `opencode` |
| `AI_BASE_URL` | `http://localhost:3001/v1` | OpenAI-compatible FreeLLMAPI endpoint |
| `AI_API_KEY` | empty | Server-side API key; never expose it in frontend code |
| `AI_MODEL` | `auto:smart` | Model/router used by direct mode |
| `AI_FALLBACK_MODELS` | `auto:fast` | Comma- or semicolon-separated fallback model IDs |
| `OPENCODE_BIN` | `opencode` | OpenCode executable path or command |
| `OPENCODE_MODEL_ID` | `auto:smart` | Model/router ID passed to OpenCode |
| `ERROR_AGENT` | `auto` | `auto`, `opencode`, or `off`; OpenCode failure diagnosis |
| `ERROR_AGENT_MODEL_ID` | `auto:fast` | Model/router used only for diagnosis |

Keep credentials in environment variables or a local, untracked environment file. Never commit API keys.

## HTTP API

- `GET /api/health` — server and AI configuration status.
- `GET /api/projects` — list projects.
- `POST /api/projects` — create a project.
- `GET /api/projects/{id}` — retrieve a project.
- `PUT /api/projects/{id}` — update a project.
- `DELETE /api/projects/{id}` — delete a project.
- `GET /api/projects/{id}/versions` — list saved versions.
- `POST /api/projects/{id}/script` — create a storyboard from a topic or from scratch.
- `POST /api/projects/{id}/generate` — generate HTML/CSS/JS from the approved script or prompt.

Example script-planning request:

```json
{
  "mode": "topic",
  "topic": "How volcanic islands are formed",
  "duration": 30,
  "visual": "auto"
}
```

Use `"mode": "surprise"` to let the AI choose the topic and creative direction.

## Examples

See [`examples/sample-storyboard.json`](examples/sample-storyboard.json) for a small example of the storyboard format used by the script planner.

## Testing

From `src/`:

```bash
go test ./...
go vet ./...
```

## Export notes

The browser export flow uses `HTMLCanvasElement.captureStream()` and `MediaRecorder` to create WebM recordings. This works for supported Canvas-based output; it does not automatically capture arbitrary DOM/CSS-only animations. Browser codec support may vary.

## Security notes

- Keep AI credentials on the server.
- Generated HTML/JavaScript is untrusted and must remain sandboxed.
- Do not treat HTML structure validation as proof that generated scripts are safe or correct.
- The OpenCode workspace restrictions reduce access but are not a substitute for OS-level or container isolation in production.

See the documents in [`docs/`](docs/) for architecture, model routing, HTML generation, security, and OpenCode details.

## Project status

Cineation is an early-stage project. AI provider availability, model routing, generated-code quality, and browser export compatibility depend on the configured services and browser environment.
