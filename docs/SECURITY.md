# Segurança e limites

- Chaves de API ficam em variáveis de ambiente no backend.
- JSON de entrada limitado a 6 MB; HTML limitado a 5 MB.
- Arquivos de projeto gravados com permissões 0600 em diretório 0700.
- IDs são tokens aleatórios hexadecimais; não são caminhos fornecidos pelo usuário.
- Timeouts HTTP e contexto por geração.
- HTML não é executado no processo Go.
- Preview em iframe sandbox sem `allow-same-origin`.

Ainda faltam autenticação, rate limiting, quotas, CSP rigorosa e proxy/allowlist de recursos externos. O sandbox não impede que um documento consuma recursos do navegador ou tente conexões de rede permitidas pelo browser. Para produção pública, implemente essas proteções antes de disponibilizar geração a usuários não confiáveis.

## Integração OpenCode

- OpenCode é opcional, executado como subprocesso separado e nunca incorporado ao binário Go.
- Cada execução recebe workspace temporário com o HTML do projeto e configuração sem segredo em texto puro.
- A chave unificada é injetada somente como `FREELLMAPI_API_KEY` no ambiente mínimo do subprocesso.
- Políticas do OpenCode negam shell, subagentes, webfetch, websearch, ferramentas de execução, skills e caminhos externos. A edição é permitida somente em `index.html`.
- O workspace é removido ao final e o backend valida o HTML resultante antes de persistir.
- Essas políticas são defesa em profundidade, não um sandbox de sistema operacional. Em produção, execute Go/OpenCode sob usuário dedicado ou contêiner sem acesso a dados sensíveis, com limites de CPU, memória, processos e rede.
