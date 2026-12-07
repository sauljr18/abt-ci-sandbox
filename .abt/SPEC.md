# SPEC - ci-sandbox

Documento de especificacao deste projeto. As secoes dos itens integrados
entram ao fim deste arquivo, uma por item, no formato `## §N <titulo>`,
escritas por `abt integrate apply`.

Projeto: ci-sandbox

## 1. CLI base

CLI mínimo em Go. O binário recebe um comando como primeiro argumento e
devolve um código de saída: 0 em sucesso, 2 em uso inválido.

1.1. `abt-ci-sandbox version` escreve a versão (`0.1.0`) e sai com código 0.
1.2. `abt-ci-sandbox hello` escreve `Olá, mundo!` e sai com código 0.
1.3. `abt-ci-sandbox hello --name <nome>` escreve `Olá, <nome>!`, com o nome
     sem os espaços das pontas; nome vazio escreve
     `erro: --name não pode ser vazio` na saída de erro e sai com código 2.
1.4. Opção desconhecida em `hello` escreve a mensagem de uso na saída de erro
     e sai com código 2; comando desconhecido sai com código 2.
1.5. Cada comando é uma função testável que recebe os argumentos e os
     escritores de saída, no padrão de `run` em `main.go`; a lógica não chama
     `os.Exit` diretamente.

