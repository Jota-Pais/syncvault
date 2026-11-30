# Contrato da API

## Convenções

| Item | Valor |
|---|---|
| Endereço base | `http://localhost:8080` |
| Formato | JSON, na requisição e na resposta |
| Dinheiro | Número inteiro em centavos: R$ 109,90 é `10990` |
| Percentual | Número inteiro: `16` é 16% |
| Data e hora | ISO 8601 com fuso horário: `2026-10-20T19:30:00-03:00` |
| Erros | Sempre no formato `ErroDTO` (ver [Erros](#erros)) |
| Listagens | Em paginas, com `page`, `size` e `sort` na query (ver [Paginacao](#paginacao-ordenacao-e-filtros)) |
| Autenticacao | Rotas de escrita pedem `Authorization: Bearer <token>`. Coluna **Token** de cada tabela |
| Documentação viva | `http://localhost:8080/swagger/index.html` |
| Contrato OpenAPI, para importar no Postman | `http://localhost:8080/swagger/doc.json` |

## Rotas

Todas as rotas abaixo funcionam. Coluna **Token**: quem pode usar a rota. Sem token, a rota de escrita devolve `401`, e com o papel errado devolve `403`.

### Produtos

| Verbo | Caminho | O que faz | Entrada | Saída | Sucesso | Erros | Token |
|---|---|---|---|---|---|---|---|
| `POST` | `/produtos` | Cadastra um produto com o estoque inicial | `ProdutoRequestDTO` | `ProdutoResponseDTO` | `201` | `400`, `401`, `403` | Lojista |
| `GET` | `/produtos` | Lista os produtos em paginas, com o estoque atual | `ProdutoFiltroDTO` na query | `PaginaDTO` de `ProdutoResponseDTO` | `200` | `400` | Nenhum |
| `GET` | `/produtos/{id}` | Busca um produto | Nenhuma | `ProdutoResponseDTO` | `200` | `400`, `404` | Nenhum |
| `PUT` | `/produtos/{id}` | Altera nome, custo e estoque | `ProdutoRequestDTO` | `ProdutoResponseDTO` | `200` | `400`, `401`, `403`, `404` | Lojista |
| `DELETE` | `/produtos/{id}` | Remove o produto. Com venda registrada devolve `400` | Nenhuma | Nenhuma | `204` | `400`, `401`, `403`, `404` | Lojista |

### Canais

Os canais Balcão, Mercado Livre e Shopee já nascem cadastrados pela migration 4. A listagem serve para quem usa a API descobrir o id de cada canal antes de registrar uma venda.

| Verbo | Caminho | O que faz | Entrada | Saída | Sucesso | Erros | Token |
|---|---|---|---|---|---|---|---|
| `POST` | `/canais` | Cadastra um canal | `CanalRequestDTO` | `CanalResponseDTO` | `201` | `400`, `401`, `403` | Lojista |
| `GET` | `/canais` | Lista os canais em paginas, com a taxa e o estoque de segurança de cada um | `CanalFiltroDTO` na query | `PaginaDTO` de `CanalResponseDTO` | `200` | `400` | Nenhum |
| `GET` | `/canais/{id}` | Busca um canal | Nenhuma | `CanalResponseDTO` | `200` | `400`, `404` | Nenhum |
| `PUT` | `/canais/{id}` | Altera nome, taxa e estoque de segurança | `CanalRequestDTO` | `CanalResponseDTO` | `200` | `400`, `401`, `403`, `404` | Lojista |
| `DELETE` | `/canais/{id}` | Remove o canal. Com venda registrada devolve `400` | Nenhuma | Nenhuma | `204` | `400`, `401`, `403`, `404` | Lojista |

### Vendas

`POST /vendas` e `PUT /vendas/{id}` são onde moram as três regras de negócio do README.

| Verbo | Caminho | O que faz | Regra | Entrada | Saída | Sucesso | Erros | Token |
|---|---|---|---|---|---|---|---|---|
| `POST` | `/vendas` | Registra uma venda e desconta a quantidade do estoque único | R1, R2 e R3 | `VendaRequestDTO` | `VendaResponseDTO` | `201` | `400`, `401`, `403`, `404` | Lojista ou vendedor |
| `GET` | `/vendas` | Lista as vendas de todos os canais em paginas | Nenhuma | `VendaFiltroDTO` na query | `PaginaDTO` de `VendaResponseDTO` | `200` | `400` | Nenhum |
| `GET` | `/vendas/{id}` | Busca uma venda | Nenhuma | Nenhuma | `VendaResponseDTO` | `200` | `400`, `404` | Nenhum |
| `PUT` | `/vendas/{id}` | Corrige a venda: devolve ao estoque a quantidade antiga e desconta a nova. Quem registrou e quando continuam os da venda original | R1, R2 e R3 | `VendaRequestDTO` | `VendaResponseDTO` | `200` | `400`, `401`, `403`, `404` | Lojista |
| `DELETE` | `/vendas/{id}` | Desfaz a venda e devolve a quantidade ao estoque | Nenhuma | Nenhuma | Nenhuma | `204` | `400`, `401`, `403`, `404` | Lojista |

As regras são conferidas nesta ordem, e a primeira que falhar barra a venda:

1. **R2**: o preço, descontada a taxa do canal, não pode ficar abaixo do custo do produto.
2. **R1**: a quantidade não pode passar do estoque do produto.
3. **R3**: a venda não pode deixar o estoque abaixo do estoque de segurança do canal.

### Paginacao, ordenacao e filtros

As listagens recebem tudo pela query, e tudo e opcional: `page` (comeca em 0, padrao 0), `size` (de 1 a 100, padrao 20) e `sort` (`campo` ou `campo,asc` ou `campo,desc`, padrao `id,asc`). Um campo fora da lista do `sort`, uma direcao que nao e `asc` nem `desc` ou um numero invalido devolvem `400`.

| Listagem | Campos do `sort` | Filtros |
|---|---|---|
| `GET /produtos` | `id`, `nome`, `custoCentavos`, `estoque` | `nome` (parte do nome, sem diferenciar maiusculas), `estoqueMax` |
| `GET /canais` | `id`, `nome`, `taxaPercentual`, `estoqueSeguranca` | `nome` |
| `GET /vendas` | `id`, `quantidade`, `precoUnitarioCentavos`, `vendidaEm` | `produtoId`, `canalId`, `vendedorId`, `de` e `ate` (`AAAA-MM-DD`, as duas pontas entram) |

### Autenticação

`POST /auth/login` é a única rota desta seção. Quem entra recebe um token e o envia, nas rotas protegidas, no cabeçalho `Authorization: Bearer <token>`.

| Verbo | Caminho | O que faz | Entrada | Saída | Sucesso | Erros | Funciona |
|---|---|---|---|---|---|---|---|
| `POST` | `/auth/login` | Confere o e-mail e a senha e devolve o token | `LoginRequestDTO` | `TokenResponseDTO` | `200` | `400`, `401` | sim |

## DTOs

O que entra não é igual ao que sai: o cliente não envia `id` nem os campos que a API decide ou calcula.

| DTO | Direção | Campos | Validações |
|---|---|---|---|
| `ProdutoRequestDTO` | entrada | `nome`, `custoCentavos`, `estoque` | os três obrigatórios; `nome` com até 255 caracteres; `custoCentavos` maior que zero; `estoque` zero ou mais |
| `ProdutoResponseDTO` | saída | `id`, `nome`, `custoCentavos`, `estoque` | Nenhuma |
| `CanalRequestDTO` | entrada | `nome`, `taxaPercentual`, `estoqueSeguranca` | os três obrigatórios; `nome` com até 100 caracteres; `taxaPercentual` de 0 a 100; `estoqueSeguranca` zero ou mais |
| `CanalResponseDTO` | saída | `id`, `nome`, `taxaPercentual`, `estoqueSeguranca` | Nenhuma |
| `VendaRequestDTO` | entrada | `produtoId`, `canalId`, `quantidade`, `precoUnitarioCentavos` | os quatro obrigatórios; `quantidade` e `precoUnitarioCentavos` maiores que zero |
| `VendaResponseDTO` | saída | `id`, `produto`, `canal`, `quantidade`, `precoUnitarioCentavos`, `recebidoCentavos`, `vendidaEm`, `vendedorId` | Nenhuma. `produto` e `canal` voltam completos, e o `produto` já com o estoque depois da venda. `recebidoCentavos` é calculado pela API: o total da venda menos a taxa do canal, arredondado para baixo. `vendidaEm` é o momento em que a API registrou a venda. `vendedorId` vem do token de quem registrou a venda, nunca do corpo |
| `LoginRequestDTO` | entrada | `email`, `senha` | os dois obrigatórios; `email` no formato de um e-mail |
| `UsuarioResponseDTO` | saída | `id`, `nome`, `email`, `papel` | Nenhuma. Nunca leva a senha nem o hash. `papel` é `LOJISTA` ou `VENDEDOR` |
| `PaginacaoDTO` | entrada, na query | `page`, `size`, `sort` | `page` zero ou mais, `size` de 1 a 100 e `sort` so com os campos da lista do recurso |
| `ProdutoFiltroDTO` | entrada, na query | `PaginacaoDTO`, `nome`, `estoqueMax` | todos opcionais, `estoqueMax` zero ou mais |
| `CanalFiltroDTO` | entrada, na query | `PaginacaoDTO`, `nome` | todos opcionais |
| `VendaFiltroDTO` | entrada, na query | `PaginacaoDTO`, `produtoId`, `canalId`, `vendedorId`, `de`, `ate` | todos opcionais, ids maiores que zero, `de` e `ate` no formato `AAAA-MM-DD` |
| `PaginaDTO` | saída | `content`, `totalElements`, `totalPages`, `number`, `size` | Nenhuma. O mesmo formato do `Page` do Spring: `content` e a lista da pagina |
| `TokenResponseDTO` | saída | `token`, `tipo`, `expiraEm`, `usuario` | Nenhuma. `tipo` é sempre `Bearer`, e `usuario` é um `UsuarioResponseDTO` |

## Exemplos

Os exemplos seguem uma história só: a loja cadastra um casaco e vende um pelo Mercado Livre.

### `POST /produtos`

Requisição:

```json
{
  "nome": "Casaco corta-vento",
  "custoCentavos": 6000,
  "estoque": 5
}
```

Resposta, `201 Created`:

```json
{
  "id": 1,
  "nome": "Casaco corta-vento",
  "custoCentavos": 6000,
  "estoque": 5
}
```

### `GET /canais`

Resposta, `200 OK`, já no formato de página:

```json
{
  "content": [
    { "id": 1, "nome": "Balcão", "taxaPercentual": 0, "estoqueSeguranca": 0 },
    { "id": 2, "nome": "Mercado Livre", "taxaPercentual": 16, "estoqueSeguranca": 2 },
    { "id": 3, "nome": "Shopee", "taxaPercentual": 20, "estoqueSeguranca": 2 }
  ],
  "totalElements": 3,
  "totalPages": 1,
  "number": 0,
  "size": 20
}
```

### `POST /vendas`

Entram só os ids; produto e canal voltam completos.

Requisição:

```json
{
  "produtoId": 1,
  "canalId": 2,
  "quantidade": 1,
  "precoUnitarioCentavos": 10990
}
```

Resposta, `201 Created`:

```json
{
  "id": 1,
  "produto": { "id": 1, "nome": "Casaco corta-vento", "custoCentavos": 6000, "estoque": 4 },
  "canal": { "id": 2, "nome": "Mercado Livre", "taxaPercentual": 16, "estoqueSeguranca": 2 },
  "quantidade": 1,
  "precoUnitarioCentavos": 10990,
  "recebidoCentavos": 9231,
  "vendidaEm": "2026-10-20T19:30:00-03:00",
  "vendedorId": 2
}
```

O Mercado Livre fica com 16% de R$ 109,90, e a loja recebe R$ 92,31. O estoque do casaco caiu de 5 para 4, e esse é o mesmo estoque que o Balcão e a Shopee enxergam.

### `POST /auth/login`

Requisição, com o lojista de teste:

```json
{
  "email": "lojista@syncvault.local",
  "senha": "lojista123"
}
```

Resposta, `200 OK`. O `token` é o que vai no cabeçalho `Authorization: Bearer <token>` das rotas protegidas, e `expiraEm` diz até quando ele vale. A resposta mostra quem entrou, mas nunca a senha:

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "tipo": "Bearer",
  "expiraEm": "2026-10-20T20:30:00-03:00",
  "usuario": { "id": 1, "nome": "Lojista", "email": "lojista@syncvault.local", "papel": "LOJISTA" }
}
```

## Erros

Todo erro sai no mesmo formato. Este é o `404` de `GET /produtos/999`:

```json
{
  "status": 404,
  "erro": "Not Found",
  "mensagem": "Produto não encontrado: 999",
  "caminho": "/produtos/999",
  "timestamp": "2026-10-20T19:30:00-03:00",
  "campos": []
}
```

No `400` de validação, a lista `campos` traz um item por campo inválido, por exemplo `{"campo": "nome", "mensagem": "nome é obrigatório"}`.

Quando uma regra de negócio barra o pedido, o `400` vem com a regra na `mensagem` e `campos` vazio. Este é o de `POST /vendas` vendendo o casaco a R$ 65,00 no Mercado Livre:

```json
{
  "status": 400,
  "erro": "Bad Request",
  "mensagem": "R2: vender a R$ 65,00 no canal Mercado Livre, com taxa de 16%, rende R$ 54,60 por unidade, abaixo do custo de R$ 60,00",
  "caminho": "/vendas",
  "timestamp": "2026-10-20T19:30:00-03:00",
  "campos": []
}
```

As mensagens das outras duas regras, com o mesmo casaco:

| Regra | Situação | `mensagem` |
|---|---|---|
| R1 | Há 4 casacos e o Balcão tenta vender 5 | `R1: estoque insuficiente: há 4 unidades do produto 1 e a venda pede 5` |
| R3 | Há 3 casacos e o Mercado Livre tenta vender 2 | `R3: o canal Mercado Livre não vende as últimas 2 unidades: há 3 em estoque, então ele vende no máximo 1` |
| R1 | Duas vendas disputam o mesmo casaco e a outra desconta o estoque primeiro | `R1: outra venda deste produto descontou o estoque ao mesmo tempo; confira o estoque e tente de novo` |

No login, e-mail que não existe e senha errada dão a mesma resposta, para quem tenta entrar não descobrir quais e-mails têm conta. Este é o `401` de `POST /auth/login`, que também leva o cabeçalho `WWW-Authenticate: Bearer`:

```json
{
  "status": 401,
  "erro": "Unauthorized",
  "mensagem": "E-mail ou senha inválidos",
  "caminho": "/auth/login",
  "timestamp": "2026-10-20T19:30:00-03:00",
  "campos": []
}
```

| Status | Quando acontece neste projeto |
|---|---|
| `400` | JSON ilegível, campo inválido no DTO de entrada ou id do caminho que não é número (`/produtos/abc`) |
| `400` | Paginacao invalida: `size` fora de 1 a 100, `page` negativo ou `sort` com campo fora da lista |
| `400` | Remover produto ou canal que tem venda registrada |
| `400` | Regra R1, R2 ou R3 violada. A `mensagem` explica a regra |
| `401` | Login com e-mail ou senha errados, ou rota protegida sem token, com token inválido ou expirado. A resposta leva o cabeçalho `WWW-Authenticate: Bearer` |
| `403` | Token válido, mas o papel do usuário (`LOJISTA` ou `VENDEDOR`) não pode usar a rota |
| `404` | Id de produto, canal ou venda que não existe |
