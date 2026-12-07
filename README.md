# abt-ci-sandbox 🧪

Repositório **temporário e público**, alvo de teste do modo autônomo do
[abt](https://github.com/sauljr18) (marco M20). Ele existe para provar que o
abt só mescla com o CI verde: aqui há um CI de verdade e um check obrigatório
na branch `main`.

- O código é um CLI mínimo em Go (`hello` e `version`), só com a biblioteca
  padrão.
- O CI (`.github/workflows/ci.yml`) roda build, vet, `gofmt` e testes.
- Será arquivado ou apagado depois do ensaio.

Nada aqui é de produção.
