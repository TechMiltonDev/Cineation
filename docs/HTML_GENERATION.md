# Contrato de geração HTML

A resposta esperada é um objeto JSON: `{"name":"...","summary":"...","html":"<!doctype html>... </html>"}`. O documento deve conter tudo o que for possível localmente. Bibliotecas externas só devem ser usadas quando justificadas e com fallback quando viável. Prefira canvas para exportação por captura; animações DOM/CSS podem ser pré-visualizadas, mas não são gravadas pelo exportador atual.

O backend aplica limite de 5 MB e verifica declaração/raiz HTML e fechamento. Isso não equivale a sanitização. O isolamento real da execução é feito no iframe sandbox do browser.
