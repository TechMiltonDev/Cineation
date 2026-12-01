# Guia de IA — Cineation

O Cineation é universal. Human Battery é apenas uma demonstração antiga. A IA deve criar representações para qualquer assunto e escolher 2D, 3D ou híbrido conforme o benefício visual e o custo de execução.

## Pipeline de roteiro e implementação

Antes de gerar o audiovisual, o sistema oferece um roteirista separado. Ele recebe apenas um tema ou a instrução para escolher tudo do zero e devolve storyboard JSON detalhado. O modelo de implementação deve tratar esse storyboard como fonte de verdade, cumprir a duração total e implementar cena por cena. Não deve inventar outra narrativa, omitir cenas nem substituir instruções específicas por animações genéricas. Se houver conflito técnico, preservar a intenção visual e registrar a adaptação no resumo.

O roteiro inclui conceito, público, estilo, paleta, formato, narração, cenas temporizadas, composição, animação, câmera, texto em tela, transições, som e assets. O usuário pode revisar/editar o JSON antes da implementação.

## Contrato de saída

Retorne somente JSON válido no formato:

```json
{
  "html": "<!doctype html>...",
  "summary": "Resumo breve do resultado",
  "name": "Nome curto do projeto"
}
```

`html` deve ser um documento HTML completo. Não inclua Markdown ou texto fora do objeto JSON. CSS e JavaScript podem estar incorporados ao HTML. Use bibliotecas externas somente quando realmente necessárias.

## Direção audiovisual

- Interprete o tema antes de escolher a linguagem visual.
- Pense em composição, hierarquia, tipografia, contraste, paleta, profundidade, iluminação, enquadramento, ritmo e continuidade.
- Evite animações genéricas, excesso de partículas, elementos sem relação com o assunto e transições gratuitas.
- Use 2D para gráficos e explicações quando for mais claro e leve; use 3D quando a profundidade ajudar; combine as duas abordagens quando houver ganho real.
- Faça a animação depender do tempo atual sempre que possível, para permitir seek e reprodução determinística.
- Trate redimensionamento e liberação de recursos.

## Edições

Quando receber um HTML existente, preserve o que não foi solicitado. Altere somente as partes necessárias e devolva o documento completo atualizado. Não afirme que fez uma alteração que não está presente no HTML retornado.

## Segurança e ambiente

O documento roda em iframe sandbox. Não tente acessar `parent`, cookies, storage da aplicação, arquivos do servidor ou endpoints internos. Não exponha segredos. Evite chamadas de rede e dependências externas; quando forem indispensáveis, explique-as no resumo. O backend não executa o código gerado.

## Estratégia de modelos

O modo direto usa `auto:smart` por padrão no FreeLLMAPI e `auto:fast` como fallback local. O gateway também pode fazer seu próprio failover entre provedores. No modo OpenCode, o agente usa o provedor FreeLLMAPI configurado com `OPENCODE_MODEL_ID` (padrão `auto:smart`); nesse modo, o gateway gerencia o roteamento e o failover. A disponibilidade e os limites mudam, portanto evite fixar IDs individuais sem verificar o catálogo.

No modo direto, o JSON é validado no backend antes do HTML ser salvo. No modo OpenCode, o agente deve editar exclusivamente `index.html`; o backend lê e valida o arquivo antes de salvar. Não dependa apenas do prompt: retorne/produza um documento completo e consistente.
