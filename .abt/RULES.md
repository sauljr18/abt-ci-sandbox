# RULES

Regras invariantes deste projeto, carregadas no inicio de todo turno. Nao
renomeie nem remova este arquivo: a automacao que le `.abt/` depende
exatamente deste nome e localizacao.

1. Nunca persista credencial, chave privada ou cadeia de conexao com senha
   embutida em memoria, em artefato gerado ou em mensagem de commit -
   mascare o valor e registre apenas a referencia a ele.
2. Trate este arquivo e `.abt/WORKFLOW.md` como a fonte de verdade de como o
   trabalho e feito neste repositorio. Em conflito com o habito de outro
   projeto, este arquivo vence.
3. Nao remova nem reescreva conteudo que ja existia neste repositorio antes
   de `.abt/` ser criado; acrescente em vez disso.

Projeto: ci-sandbox


## Regras do projeto

4. Somente biblioteca padrão do Go: não adicione dependências ao `go.mod`.
5. Todo comportamento novo tem teste em tabela (`[]struct{...}` com
   `t.Run`) no pacote `main`.
6. Mensagens voltadas ao usuário são em português do Brasil.
7. Este repositório é público: nada de dado da empresa, credencial ou
   endereço interno em código, commit ou PR.
