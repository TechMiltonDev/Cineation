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

`AI_MODEL` escolhe o modelo principal. `AI_FALLBACK_MODELS` aceita IDs de modelos separados por vírgula, ponto e vírgula ou quebra de linha. O padrão do projeto é `auto:smart` com `auto:fast` como fallback.

**Importante:** nomes de provedores (Google AI Studio, Groq, Mistral, OpenRouter etc.) não são, por si só, IDs de modelos. Para montar uma cadeia de fallback realmente independente, copie os IDs exatos de modelos que aparecem no catálogo do seu FreeLLMAPI e configure, por exemplo:

```powershell
$env:AI_MODEL = "ID_EXATO_DO_MODELO_PRINCIPAL"
$env:AI_FALLBACK_MODELS = "ID_EXATO_DE_OUTRO_PROVEDOR;ID_EXATO_DE_UM_TERCEIRO"
```

Não invente IDs nem presuma que um provedor saudável tenha cota para todo modelo. A lista de provedores configurados no painel indica quais integrações estão cadastradas; o catálogo do gateway é a fonte dos IDs efetivamente roteáveis.

### Consentimento, autenticação e limites

- Respostas de consentimento (por exemplo, modelos do UnoRouter que exigem autorização de provedores) são identificadas separadamente. O Cineation tenta o próximo ID explicitamente configurado, em vez de expor o texto bruto da resposta ou repetir a mesma tentativa.
- Erros de chave unificada/autenticação não são repetidos em todos os modelos, pois normalmente exigem corrigir a credencial.
- HTTP 429 é tratado como limite/cooldown. O tempo informado em `Retry-After` aparece na mensagem para orientar uma nova tentativa.
- Provedores que o painel marcou como problemáticos por saldo, verificação ou vínculo de conta devem permanecer fora da cadeia até serem regularizados. No estado informado, isso inclui Reka, NaraRouter e ModelScope.
- Uma integração marcada como saudável ainda pode ter modelos específicos indisponíveis, sem cota ou sujeitos a consentimento. O Cineation não consegue deduzir isso apenas pelo nome do provedor.

O backend nunca precisa receber nem armazenar as chaves individuais desses provedores: ele usa somente a chave unificada do gateway.

## Modo OpenCode

`OPENCODE_MODEL_ID` define o ID encaminhado ao FreeLLMAPI (padrão `auto:smart`). O OpenCode usa um provedor customizado OpenAI-compatible apontando para `AI_BASE_URL`; a chave é passada em `FREELLMAPI_API_KEY` no ambiente mínimo do subprocesso. Não configure outro provedor de inferência no OpenCode para esse fluxo, a menos que queira deliberadamente mudar a arquitetura.

O OpenCode pode realizar múltiplas chamadas e ferramentas. Não é necessariamente mais barato em tokens que o modo direto. A recomendação é manter `direct` como padrão econômico e ativar `opencode` quando o benefício do agente justificar o custo.
