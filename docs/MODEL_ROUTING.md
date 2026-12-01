# Roteamento e seleção de modelos

## Recomendação

Use o FreeLLMAPI como gateway único de inferência. O Cineation oferece dois motores:

- `AI_ENGINE=direct`: o Go chama Chat Completions diretamente. É o caminho mais simples e tende a consumir menos chamadas.
- `AI_ENGINE=opencode`: o Go chama a CLI OpenCode, que usa o FreeLLMAPI como provedor OpenAI-compatible. Use quando o fluxo precisar de agente, leitura/edição de arquivos e correções em várias etapas.

## Modelos

- `auto:smart`: escolha padrão para geração audiovisual e edição complexa.
- `auto:fast`: fallback ou tarefas em que latência é mais importante.

O FreeLLMAPI mantém catálogo, disponibilidade e failover próprios. Evite manter uma lista fixa de nomes de modelos que podem não existir ou não estar habilitados na instância. Consulte o catálogo atual do gateway quando quiser fixar um modelo específico.

## Modo direto

`AI_MODEL` escolhe o modelo principal. `AI_FALLBACK_MODELS` aceita nomes separados por vírgula, ponto e vírgula ou quebra de linha. O padrão do projeto é `auto:smart` com `auto:fast` como fallback. O backend solicita JSON Object e valida os campos antes de aceitar o HTML.

## Modo OpenCode

`OPENCODE_MODEL_ID` define o ID encaminhado ao FreeLLMAPI (padrão `auto:smart`). O OpenCode usa um provedor customizado OpenAI-compatible apontando para `AI_BASE_URL`; a chave é passada em `FREELLMAPI_API_KEY` no ambiente mínimo do subprocesso. Não configure outro provedor de inferência no OpenCode para esse fluxo, a menos que queira deliberadamente mudar a arquitetura.

O OpenCode pode realizar múltiplas chamadas e ferramentas. Não é necessariamente mais barato em tokens que o modo direto. A recomendação é manter `direct` como padrão econômico e ativar `opencode` quando o benefício do agente justificar o custo.
