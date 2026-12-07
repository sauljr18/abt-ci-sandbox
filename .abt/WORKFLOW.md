# WORKFLOW

Procedimentos de execucao deste projeto - como um item de trabalho passa de
pendente a concluido. Leia junto com `.abt/RULES.md`, que traz as regras
invariantes.

1. Leia o escopo do item antes de escrever qualquer coisa: a secao exata que
   ele referencia, nunca a especificacao inteira.
2. Faca a menor mudanca que satisfaz o criterio de aceite; nao misture
   limpeza sem relacao com o item.
3. Todo gate mecanico (build, testes, formatacao) precisa passar antes de um
   item ser marcado como concluido. Gate que falha e corrigido, nunca
   pulado.
4. Registre o resultado onde o item e rastreado; nao deixe um item de
   trabalho em estado ambiguo.

Projeto: ci-sandbox


## Comandos do projeto

- Compilar e analisar: `go build ./... && go vet ./...` (exit 0)
- Testar: `go test ./... -count=1` (exit 0)
- Formatação: `gofmt -l .` não lista nenhum arquivo
- O CI do GitHub Actions (`.github/workflows/ci.yml`, job `ci`) roda os três
  acima e é o check obrigatório da branch `main`.
