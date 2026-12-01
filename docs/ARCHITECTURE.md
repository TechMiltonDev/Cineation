# Arquitetura do Cineation

O backend é um serviço Go pequeno e independente. `cmd/server` compõe os módulos; `internal/server` expõe HTTP e incorpora a interface; `internal/ai` encapsula Chat Completions, roteamento e fallback direto; `internal/opencode` integra a CLI externa OpenCode; `internal/projects` mantém projetos JSON locais e versões; `internal/validation` aplica limites estruturais mínimos. O frontend em `internal/server/public/` não exige build nem framework.

O FreeLLMAPI é o provedor único recomendado. No modo `direct`, Go chama o gateway diretamente. No modo `opencode`, Go prepara um workspace temporário e inicia `opencode run`; a CLI lê a configuração customizada OpenAI-compatible e encaminha a inferência ao FreeLLMAPI. O binário Go não incorpora Node.js nem OpenCode.

O workspace do OpenCode contém apenas `index.html` e `opencode.json`. A política nega shell, subagentes, webfetch, websearch, execução de código e acesso a diretórios externos; somente `index.html` pode ser editado. O processo recebe um ambiente mínimo e o diretório é removido ao final. Para produção, complemente essas medidas com isolamento de processo/contêiner e limites de recursos.

O HTML gerado é um artefato do projeto. Não é interpretado nem executado pelo servidor. O navegador o recebe em `iframe srcdoc` com sandbox sem `allow-same-origin`. O backend não renderiza frames nem calcula animações.
