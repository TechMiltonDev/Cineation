# OpenCode + FreeLLMAPI

## Papel de cada componente

- **Cineation/Go:** recebe pedidos, controla projetos e versões, prepara o workspace e valida o HTML final.
- **OpenCode:** atua como agente de código para ler e editar o HTML em etapas quando necessário.
- **FreeLLMAPI:** é o provedor de inferência do OpenCode, usando a API OpenAI-compatible e a chave unificada.
- **Navegador:** executa a prévia isolada; Go e OpenCode não renderizam os frames.

## Ativação

Instale e deixe a CLI `opencode` disponível no `PATH`. Depois configure: 

```bash
export AI_ENGINE="opencode"
export AI_BASE_URL="http://localhost:3001/v1"
export AI_API_KEY="sua-chave-unificada-do-freellmapi"
export OPENCODE_BIN="opencode"
export OPENCODE_MODEL_ID="auto:smart"
go run ./cmd/server
```

No PowerShell, use `$env:NOME="valor"` para cada variável. A variável `AI_API_KEY` nunca vai para o frontend. O Go passa a chave ao subprocesso como `FREELLMAPI_API_KEY`, que é a variável declarada no provider customizado.

O OpenCode é configurado por execução com o provider `freellmapi`, o pacote OpenAI-compatible `@opencode/ai/providers/openai-compatible`, `AI_BASE_URL` e `OPENCODE_MODEL_ID`. A chave não é escrita no arquivo `opencode.json`. O ID padrão `auto:smart` permite que o FreeLLMAPI faça o roteamento; `auto:fast` pode ser selecionado para priorizar latência.

## Segurança e limites

Cada execução cria um diretório temporário com `index.html` e `opencode.json`. O agente só pode editar `index.html`. As políticas negam shell, subagentes, execução de código, skills, webfetch, websearch e acesso a caminhos externos. O processo recebe um ambiente mínimo, tem timeout e o diretório é removido no fim. O backend valida o HTML e aplica o limite de 5 MB antes de salvar.

Essas políticas reduzem a superfície de acesso, mas não equivalem a um sandbox do sistema operacional. Em produção, rode OpenCode sob usuário dedicado ou contêiner, sem montar diretórios pessoais, arquivos de credenciais ou sockets sensíveis, com limites de CPU, memória, processos e rede.

## Quando usar cada motor

- `direct`: recomendado para geração simples, menor overhead e menor número de chamadas.
- `opencode`: use para tarefas de edição/correção mais complexas em que um agente com ferramentas compense as chamadas adicionais.

O modo OpenCode não é automaticamente mais barato em tokens. Ele pode chamar o modelo mais de uma vez e usar ferramentas. O modo direto continua disponível com `AI_ENGINE=direct`.

## Diagnóstico

- Se `/api/health` retornar `providerConfigured: false`, verifique `AI_API_KEY` e se a CLI está no `PATH`.
- Se o OpenCode não encontrar o modelo, confirme o ID atual no catálogo FreeLLMAPI e ajuste `OPENCODE_MODEL_ID`.
- Se o provedor não conectar, confira `AI_BASE_URL`, que deve apontar para a base OpenAI-compatible, normalmente terminada em `/v1`.
- O modo OpenCode exige que a CLI e seus componentes estejam instalados separadamente; eles não fazem parte do binário Go.


## Diagnóstico automático de falhas

O OpenCode pode ser chamado após falhas de roteiro ou geração HTML, independentemente do motor principal. `ERROR_AGENT=auto` (padrão) ativa quando a CLI e `AI_API_KEY` estão disponíveis; `ERROR_AGENT=opencode` solicita explicitamente; `ERROR_AGENT=off` desativa. `ERROR_AGENT_MODEL_ID` define o modelo (padrão `auto:fast`). O agente recebe apenas a operação e os erros sanitizados, não recebe chaves nem respostas brutas dos provedores. Usa agente somente de planejamento, workspace temporário, sem shell, edição, rede ou subagentes, e limite de 30 segundos. Se falhar, o erro original é retornado. O agente recomenda ações, mas não altera automaticamente modelos ou credenciais.
