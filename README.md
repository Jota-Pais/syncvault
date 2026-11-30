# SyncVault

Estoque único para uma loja que vende ao mesmo tempo no balcão, no Mercado Livre e na Shopee: toda venda, de qualquer canal, desconta do mesmo estoque, e o sistema barra a venda que daria prejuízo ou que deixaria um marketplace vender a última peça.

Projeto da disciplina de Backend (Engenharia de Software, SATC). **Entrega final: API completa, com a carta C4.** Feito em **Go**, com a autorização do professor para usar outra linguagem. A seção [Go no lugar de Java](#go-no-lugar-de-java) mostra onde cada critério da revisão aparece no projeto.

## Índice

- [Integrantes](#integrantes)
- [O problema](#o-problema)
- [Tecnologias](#tecnologias)
- [Go no lugar de Java](#go-no-lugar-de-java)
- [Arquitetura](#arquitetura)
- [Entidades](#entidades)
- [Rotas](#rotas)
- [Autenticação (carta C4)](#autenticação-carta-c4)
- [Como executar](#como-executar)
- [Situação do projeto](#situação-do-projeto)
- [Documentação](#documentação)

## Integrantes

| Nome | GitHub |
|---|---|
| João Carlos Pais | [@Jota-Pais](https://github.com/Jota-Pais) |
| Gabriel Ugione | [@tpswrds1345ggzc-svg](https://github.com/tpswrds1345ggzc-svg) |
| Arthur Santin | [@ArthurSSantin](https://github.com/ArthurSSantin) |

## O problema

**Tema sorteado:** Varejo e E-commerce.

Lojas pequenas que vendem no balcão e em marketplaces controlam o estoque de cada canal separado, muitas vezes numa planilha. Quando uma peça sai no balcão, o anúncio do Mercado Livre continua no ar, e a loja vende o que não tem: precisa cancelar a venda e perde reputação no marketplace. E como cada marketplace fica com uma comissão diferente, é fácil vender abaixo do custo sem perceber. O SyncVault mantém um estoque só para todos os canais e confere cada venda antes de aceitá-la.

**Quem usa o sistema:**

| Quem | O que faz no sistema |
|---|---|
| Lojista | Cadastra os produtos com o custo e o estoque inicial, e acompanha o estoque único |
| Vendedor | Registra cada venda, do balcão ou dos marketplaces, com o canal e o preço praticado |

**Regras de negócio.** O grupo criou as três regras olhando para os prejuízos do estoque separado: vender o que já saiu, vender abaixo do custo por causa da comissão e vender pelo marketplace a peça que, na verdade, já foi vendida no balcão e o anúncio ainda não sabe.

| # | Regra | Onde está no código | Rota que usa |
|---|---|---|---|
| R1 | Uma venda não pode passar do estoque do produto, mesmo com duas vendas chegando ao mesmo tempo pela última peça | `VendaService` (`conferirEstoque`) e `VendaRepository.SalvarDescontandoEstoque` | `POST /vendas` e `PUT /vendas/{id}` |
| R2 | O preço, descontada a comissão do canal, não pode ficar abaixo do custo do produto: a loja não vende no prejuízo | `VendaService` (`conferirR2`) | `POST /vendas` e `PUT /vendas/{id}` |
| R3 | Um marketplace não pode vender as últimas unidades do produto: cada canal tem um estoque de segurança, porque o marketplace atualiza o estoque com atraso. O balcão vende até a última | `VendaService` (`conferirEstoque`) e `VendaRepository.SalvarDescontandoEstoque` | `POST /vendas` e `PUT /vendas/{id}` |

As regras são conferidas na ordem R2, R1 e R3. Quando uma delas barra a venda, a API devolve `400` com a regra explicada na mensagem. Na alteracao de uma venda (`PUT /vendas/{id}`) as tres valem de novo, contando que a quantidade da venda antiga volta para o estoque.

**Fora do escopo:** a conexao automatica com as APIs do Mercado Livre e da Shopee (as vendas de la sao registradas pela API do SyncVault) e a tela de frontend.

## Tecnologias

| O quê | Qual |
|---|---|
| Linguagem | Go 1.27 |
| Framework web | Gin |
| Validação | go-playground/validator, pelas tags `binding` do Gin |
| Acesso ao banco | GORM |
| Banco de dados | PostgreSQL 16, em Docker |
| Migrations | golang-migrate |
| Configuracao | Arquivo `.env` na raiz, lido pelo Docker Compose e pela API |
| Autenticação | Token JWT (HS256) e senha com PBKDF2-SHA256, os dois só com a biblioteca padrão do Go |
| Documentação da API | swaggo (Swagger UI) |
| Execução | Docker Compose: o banco e a API, compilada pelo `Dockerfile` |

## Go no lugar de Java

**Por que Go.** O ponto mais delicado do problema é a disputa pela última peça: o balcão e um marketplace vendendo o mesmo produto no mesmo segundo. Em Go, cada requisição roda numa *goroutine*, que custa poucos KB, então a API aguenta muitas vendas simultâneas com pouca memória. A garantia de que só uma leva a peça é do banco: a conferência do estoque e o desconto são o mesmo `UPDATE`, numa transação com a gravação da venda. No teste do grupo, 10 vendas simultâneas disputaram um produto com 5 unidades no Mercado Livre (estoque de segurança 2): passaram exatamente 3, e o estoque parou em 2.

**Cada peça da disciplina, em Go:**

| Na disciplina (Java) | No SyncVault (Go) |
|---|---|
| `@RestController` e `@GetMapping` | Controller com o método `RegistrarRotas`, que liga cada verbo e caminho a um método |
| `@Valid` com `@NotBlank`, `@Positive`... | `ShouldBindJSON` no Controller, com as tags `binding` dos DTOs (`required`, `gt=0`...) |
| `record` como DTO | `struct` em `internal/dto`, separada da entidade |
| `@Entity` e `@Table` | `struct` em `internal/model`, com as tags `gorm` (coluna de cada campo) e o método `TableName` |
| `JpaRepository` | `struct` em `internal/repository` com `Salvar`, `Listar`, `BuscarPorID`, `Atualizar` e `Remover` |
| `Pageable` e `Page` | `PaginacaoDTO` (`page`, `size` e `sort` na query) e `PaginaDTO`, que responde no mesmo formato do Spring (`content`, `totalElements`, `totalPages`, `number` e `size`) |
| `application.properties` | O arquivo `.env` da raiz, com o banco e o segredo do token |
| Flyway (`V1__criar_livros.sql`) | golang-migrate (`000001_criar_produtos.up.sql`), aplicado quando a API sobe |
| `ddl-auto=validate` | `config.ValidarEntidades`: se uma struct não bater com a tabela, a API não sobe e diz qual coluna falta |
| Injeção de dependência do Spring | Construtores `NovoXxx`, chamados em `main.go` de baixo para cima: Repository e Mapper, Service, Controller |
| `RecursoNaoEncontradoException` e `LivroNaoEncontradoException` | `service.RecursoNaoEncontradoError`, criado por `ProdutoNaoEncontrado`, `CanalNaoEncontrado` e `VendaNaoEncontrada` |
| `RegraDeNegocioException` | `service.RegraDeNegocioError` |
| `@RestControllerAdvice` (`ApiExceptionHandler`) | `controller.TratarErros`, que transforma cada erro no `ErroDTO` |
| springdoc-openapi | swaggo: comentários `@Summary`, `@Router`... nos Controllers, gerados na pasta `swagger/` |

**Onde cada critério da revisão aparece:**

| Critério | No SyncVault |
|---|---|
| P1 Sobe pelo README | [Como executar](#como-executar): só Docker, com `docker compose up -d --build`, que sobe o banco e a API sem precisar instalar Go |
| P2 Camadas | Uma pasta por camada em `internal/`: `controller`, `service`, `mapper`, `repository`, `model` e `dto`, com os nomes da convenção (`ProdutoController`, `ProdutoService`...) |
| P3 Banco e entidades | As migrations em `migrations/` criam as tabelas e as chaves estrangeiras; as structs de `internal/model` batem com elas, e `config.ValidarEntidades` confere isso a cada subida. O GORM nunca cria tabela (não usamos `AutoMigrate`) |
| P4 DTOs | `internal/dto` tem o DTO de entrada, com as validações, e o de saída das três entidades. Nenhum arquivo de `internal/controller` importa `internal/model` |
| P5 Estrutura completa e documentada | As três entidades têm Repository, Mapper, Service e Controller, ligados pelo construtor em `main.go`; todo arquivo de `internal/` começa com o cabeçalho `CAMADA`, `RESPONSABILIDADE` e `SITUAÇÃO`; o [mapa da estrutura](#arquitetura) lista todos |
| P6 API simples | CRUD completo de produtos, canais e vendas (`POST`, `GET`, `GET /{id}`, `PUT` e `DELETE`): campo inválido devolve `400`, e id que não existe devolve `404` pelo `ProdutoNaoEncontrado` do Service |
| P7 Regras implementadas | R1, R2 e R3 no `VendaService`; regra violada lança `RegraDeNegocioError`, que vira `400` |
| P8 Regras que atendem ao tema | Ver [O problema](#o-problema): as três regras nascem dos prejuízos de vender em vários canais com estoque separado |
| P9 Código igual ao desenho | As colunas de `docs/modelo-de-dominio.md` são as das migrations e das structs; as rotas de `docs/contrato-da-api.md` são as dos Controllers |
| P10 README | Este arquivo |

## Arquitetura

A API é organizada em camadas. Uma requisição entra pelo Controller, passa pelo Service, que aplica as regras de negócio, e chega ao banco pelo Repository; a resposta faz o caminho de volta. O Mapper converte DTO em entidade e entidade em DTO.

**Mapa da estrutura:**

| Entidade | Migration | Model | Repository | DTOs | Mapper | Service | Controller |
|---|---|---|---|---|---|---|---|
| Produto | `000001_criar_produtos.up.sql`, pronta | `Produto`, pronta | `ProdutoRepository`, pronto | `ProdutoRequestDTO`, `ProdutoResponseDTO`, prontos | `ProdutoMapper`, implementado | `ProdutoService`, implementado | `ProdutoController`, implementado |
| Canal | `000002_criar_canais.up.sql` e `000004_cadastrar_canais.up.sql`, prontas | `Canal`, pronta | `CanalRepository`, pronto | `CanalRequestDTO`, `CanalResponseDTO`, prontos | `CanalMapper`, implementado | `CanalService`, implementado | `CanalController`, implementado |
| Venda | `000003_criar_vendas.up.sql` e `000007_vendedor_na_venda.up.sql`, prontas | `Venda`, pronta | `VendaRepository`, pronto | `VendaRequestDTO`, `VendaResponseDTO`, prontos | `VendaMapper`, implementado | `VendaService`, implementado (R1, R2 e R3) | `VendaController`, implementado |
| Usuario | `000005_criar_usuarios.up.sql` e `000006_cadastrar_usuarios.up.sql`, prontas | `Usuario`, pronta | `UsuarioRepository`, pronto | `LoginRequestDTO`, `TokenResponseDTO`, prontos | Nenhum | `AuthService` e `TokenService`, implementados | `AuthController`, implementado |

Os arquivos de cada entidade ficam em `internal/<camada>/`, com o nome da entidade: `internal/service/venda_service.go`, por exemplo. Também fazem parte do projeto, sem ser de uma entidade só:

| Arquivo | O que faz |
|---|---|
| `Dockerfile` | Monta a imagem da API: compila o Go numa etapa e deixa só o executável e as migrations na imagem final |
| `docker-compose.yml` | Sobe o banco e a API; a API só liga depois que o banco está pronto |
| `.env` | As variaveis do ambiente local: banco, usuario, senha, `DATABASE_URL` e `JWT_SECRET`. So valores de desenvolvimento |
| `internal/config/env.go` | Le o `.env` quando a API roda com `go run` |
| `main.go` | Liga tudo: conecta no banco, roda as migrations, confere as entidades, monta as camadas e sobe a API na porta 8080 |
| `internal/config/database.go` | Abre a conexão com o PostgreSQL |
| `internal/config/migrations.go` | Aplica as migrations que ainda não rodaram |
| `internal/config/validar_entidades.go` | Confere se cada struct de `model` bate com a sua tabela |
| `internal/config/swagger.go` | Publica o Swagger UI |
| `swagger/` | O contrato OpenAPI gerado pelo `swag` a partir dos comentários `@` dos Controllers. Não se edita à mão |
| `internal/service/erros.go` | Os erros do domínio: não encontrado (`404`) e regra violada (`400`) |
| `internal/controller/parametros.go` | Lê o `{id}` do caminho; um id que não é número vira `400` |
| `internal/controller/rotas.go` | Junta o token e o papel exigido na frente de cada rota de escrita |
| `internal/middleware/auth.go` | `Autenticar` confere o token (`401`) e `ExigirPapel` confere o papel (`403`) |
| `internal/dto/pagina_dto.go` | `PaginacaoDTO` e `PaginaDTO`, a paginacao das listagens |
| `internal/service/paginacao.go` | Confere o `sort` contra a lista de campos aceitos e monta a pagina |
| `internal/repository/paginacao.go` | Conta o total e busca so a pagina pedida |
| `internal/controller/tratamento_de_erros.go` | `TratarErros`: transforma cada erro das rotas em `400`, `401`, `403`, `404` ou `500` no formato `ErroDTO` |
| `internal/dto/erro.go` | `ErroDTO` e `CampoErroDTO`, o formato único de erro |

Os tres canais (Balcao, Mercado Livre e Shopee) nascem com a migration 4, e o lojista pode cadastrar outros ou mudar a taxa pela API.

## Entidades

| Entidade | O que representa | Como se relaciona |
|---|---|---|
| Produto | Um item à venda, com um estoque só para todos os canais | Aparece em várias vendas |
| Canal | Onde a loja vende: Balcão, Mercado Livre ou Shopee, com a comissão e o estoque de segurança de cada um | Registra várias vendas |
| Venda | A venda de um produto por um canal, com a quantidade e o preço praticado | Pertence a um produto e a um canal |

Atributos, tipos e o diagrama das tabelas estão em [docs/modelo-de-dominio.md](docs/modelo-de-dominio.md). Dinheiro é sempre um número inteiro em centavos: R$ 109,90 é `10990`.

## Rotas

Coluna **Token**: quem pode usar a rota. As rotas de leitura (`GET`) sao abertas.

| Verbo | Caminho | O que faz | Regra | Token | Sucesso | Erros |
|---|---|---|---|---|---|---|
| `POST` | `/auth/login` | Confere o email e a senha e devolve o token | Nenhuma | Nenhum | `200` | `400`, `401` |
| `POST` | `/produtos` | Cadastra um produto com o estoque inicial | Nenhuma | Lojista | `201` | `400`, `401`, `403` |
| `GET` | `/produtos` | Lista os produtos em paginas, com o estoque atual. Filtros: `nome` e `estoqueMax` | Nenhuma | Nenhum | `200` | `400` |
| `GET` | `/produtos/{id}` | Busca um produto pelo id | Nenhuma | Nenhum | `200` | `400`, `404` |
| `PUT` | `/produtos/{id}` | Altera nome, custo e estoque do produto | Nenhuma | Lojista | `200` | `400`, `401`, `403`, `404` |
| `DELETE` | `/produtos/{id}` | Remove o produto. Produto com venda nao sai, para o historico ficar inteiro | Nenhuma | Lojista | `204` | `400`, `401`, `403`, `404` |
| `POST` | `/canais` | Cadastra um canal, com a taxa e o estoque de seguranca | Nenhuma | Lojista | `201` | `400`, `401`, `403` |
| `GET` | `/canais` | Lista os canais em paginas, com a taxa e o estoque de segurança. Filtro: `nome` | Nenhuma | Nenhum | `200` | `400` |
| `GET` | `/canais/{id}` | Busca um canal pelo id | Nenhuma | Nenhum | `200` | `400`, `404` |
| `PUT` | `/canais/{id}` | Altera o canal, por exemplo quando o marketplace muda a comissao | Nenhuma | Lojista | `200` | `400`, `401`, `403`, `404` |
| `DELETE` | `/canais/{id}` | Remove o canal. Canal com venda nao sai | Nenhuma | Lojista | `204` | `400`, `401`, `403`, `404` |
| `POST` | `/vendas` | Registra uma venda e desconta do estoque único | R1, R2 e R3 | Lojista ou vendedor | `201` | `400`, `401`, `403`, `404` |
| `GET` | `/vendas` | Lista as vendas em paginas, com produto e canal completos. Filtros: `produtoId`, `canalId`, `vendedorId`, `de` e `ate` | Nenhuma | Nenhum | `200` | `400` |
| `GET` | `/vendas/{id}` | Busca uma venda pelo id | Nenhuma | Nenhum | `200` | `400`, `404` |
| `PUT` | `/vendas/{id}` | Corrige a venda e acerta o estoque: devolve a quantidade antiga e desconta a nova | R1, R2 e R3 | Lojista | `200` | `400`, `401`, `403`, `404` |
| `DELETE` | `/vendas/{id}` | Desfaz a venda e devolve a quantidade ao estoque | Nenhuma | Lojista | `204` | `400`, `401`, `403`, `404` |

Exemplo de requisição:

```http
POST /vendas
Content-Type: application/json

{
  "produtoId": 1,
  "canalId": 2,
  "quantidade": 1,
  "precoUnitarioCentavos": 10990
}
```

Resposta, `201 Created`. Entram os ids; produto e canal voltam completos, o produto já com o estoque depois da venda, e `recebidoCentavos` mostra quanto a loja recebe depois da comissão do Mercado Livre:

```json
{
  "id": 1,
  "produto": { "id": 1, "nome": "Casaco corta-vento", "custoCentavos": 6000, "estoque": 4 },
  "canal": { "id": 2, "nome": "Mercado Livre", "taxaPercentual": 16, "estoqueSeguranca": 2 },
  "quantidade": 1,
  "precoUnitarioCentavos": 10990,
  "recebidoCentavos": 9231,
  "vendidaEm": "2026-10-20T19:30:00-03:00"
}
```

### Erros

Todo erro sai no mesmo formato. Este é o `400` da regra R2, quando alguém tenta vender o casaco a R$ 65,00 no Mercado Livre:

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

Um campo inválido também devolve `400`, com a lista `campos` dizendo qual campo corrigir. Um produto ou canal que não existe devolve `404`.

### Paginacao, ordenacao e filtros

As tres listagens (`GET /produtos`, `GET /canais` e `GET /vendas`) respondem em paginas, como o `Pageable` do Spring. Tudo vai na query e tudo e opcional:

| Parametro | O que faz | Padrao |
|---|---|---|
| `page` | Numero da pagina, comecando em 0 | `0` |
| `size` | Itens por pagina, de 1 a 100 | `20` |
| `sort` | Campo e direcao, como `nome,asc` ou `estoque,desc` | `id,asc` |

O `sort` so aceita os campos da lista de cada recurso, e qualquer outro devolve `400`. Assim nada que o cliente escreve entra direto no SQL.

| Recurso | Campos do `sort` | Filtros |
|---|---|---|
| `/produtos` | `id`, `nome`, `custoCentavos`, `estoque` | `nome` (parte do nome, sem diferenciar maiusculas) e `estoqueMax` (estoque ate este valor) |
| `/canais` | `id`, `nome`, `taxaPercentual`, `estoqueSeguranca` | `nome` |
| `/vendas` | `id`, `quantidade`, `precoUnitarioCentavos`, `vendidaEm` | `produtoId`, `canalId`, `vendedorId`, `de` e `ate` (datas no formato `AAAA-MM-DD`, com as duas pontas incluidas) |

Exemplo: os produtos com ate 3 unidades, do menor estoque para o maior.

```http
GET /produtos?estoqueMax=3&sort=estoque,asc&page=0&size=2
```

Resposta, `200 OK`:

```json
{
  "content": [
    { "id": 3, "nome": "Camisa", "custoCentavos": 7000, "estoque": 1 },
    { "id": 1, "nome": "Casaco corta-vento", "custoCentavos": 6000, "estoque": 3 }
  ],
  "totalElements": 2,
  "totalPages": 1,
  "number": 0,
  "size": 2
}
```

O contrato completo, com todas as rotas e os DTOs, está em [docs/contrato-da-api.md](docs/contrato-da-api.md).

## Autenticação (carta C4)

A carta-desafio do grupo é a **C4, Guardião**: só quem entrou no sistema usa as rotas de escrita. O usuário faz o login, recebe um token JWT e o envia, nas rotas protegidas, no cabeçalho `Authorization`.

| Resposta | Quando |
|---|---|
| `401` | E-mail ou senha errados no login, ou rota protegida sem token, com token inválido ou expirado |
| `403` | Token válido, mas o papel do usuário não pode usar a rota |

Existem dois papéis. O **lojista** pode tudo: cadastrar, alterar e remover produtos, canais e vendas. O **vendedor** só registra vendas, e recebe `403` nas outras rotas de escrita. As rotas de leitura (`GET`) continuam abertas.

### Usuários de teste

A migration 6 cadastra um usuário de cada papel, para o login funcionar logo depois do `docker compose up`. São senhas só de desenvolvimento.

| Papel | E-mail | Senha |
|---|---|---|
| `LOJISTA` | `lojista@syncvault.local` | `lojista123` |
| `VENDEDOR` | `vendedor@syncvault.local` | `vendedor123` |

A senha nunca é guardada: o banco só tem o hash dela (PBKDF2-SHA256, com um salt aleatório para cada usuário).

### Como usar

1. Faça o login e copie o `token` da resposta:

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "lojista@syncvault.local", "senha": "lojista123"}'
```

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "tipo": "Bearer",
  "expiraEm": "2026-10-20T20:30:00-03:00",
  "usuario": { "id": 1, "nome": "Lojista", "email": "lojista@syncvault.local", "papel": "LOJISTA" }
}
```

2. Envie o token, com a palavra `Bearer` na frente, nas rotas protegidas:

```bash
curl -X POST http://localhost:8080/vendas \
  -H "Authorization: Bearer <cole o token aqui>" \
  -H "Content-Type: application/json" \
  -d '{"produtoId": 1, "canalId": 2, "quantidade": 1, "precoUnitarioCentavos": 10990}'
```

No Swagger UI, clique em **Authorize**, cole `Bearer <token>` e as rotas passam a enviar o cabeçalho sozinhas.

### Erro de login

E-mail que não existe e senha errada dão a mesma resposta, para quem tenta entrar não descobrir quais e-mails têm conta. É um `401`, com o cabeçalho `WWW-Authenticate: Bearer`:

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

O `403` sai no mesmo formato `ErroDTO`, com `"status": 403` e `"erro": "Forbidden"`.

## Como executar

### Só com Docker: o jeito para rodar e corrigir

Não precisa instalar Go nem nada além do Docker: a API é compilada dentro do próprio Docker.

**Pré-requisitos:** Git e o [Docker Desktop](https://www.docker.com/products/docker-desktop/) instalado e **aberto**. Ele está pronto quando aparece **Engine running** no canto inferior esquerdo da janela dele.

```bash
git clone https://github.com/Jota-Pais/syncvault.git
cd syncvault
docker compose up -d --build
```

O último comando faz tudo:

1. monta a imagem da API pelo `Dockerfile`, compilando o código Go dentro do Docker;
2. sobe o PostgreSQL, na porta 5439;
3. espera o banco ficar pronto e sobe a API, na porta 8080;
4. a API aplica as migrations sozinha: cria as tabelas e cadastra os três canais e os dois usuarios de teste.

O banco, o usuario, a senha e o segredo do token vem do arquivo `.env` da raiz, que ja esta no repositorio. Nao precisa criar nem mudar nada.

Na primeira vez, ele demora de 2 a 5 minutos, porque baixa a imagem do Go e as bibliotecas. Nas próximas, leva segundos.

Para conferir se está tudo no ar:

```bash
docker compose ps
```

Tem que aparecer o `syncvault-postgres` como `healthy` e o `syncvault-api` como `Up`. Aí é só abrir no navegador:

| Endereço | O que é |
|---|---|
| <http://localhost:8080/swagger/index.html> | Swagger UI: as rotas, com **Try it out** para enviar requisições |
| <http://localhost:8080/swagger/doc.json> | O contrato OpenAPI em JSON |

Para testar as rotas, use o Swagger UI ou o **Postman**. No Postman, importe todas as rotas de uma vez: **Import** → **Link** → `http://localhost:8080/swagger/doc.json`.

### Para ver as regras funcionando

No Swagger UI, cadastre um produto com custo de R$ 60,00 e 5 unidades (`POST /produtos` com `"custoCentavos": 6000` e `"estoque": 5`) e veja os canais em `GET /canais`. Depois, em `POST /vendas`:

1. Venda 1 unidade pelo Mercado Livre (canal 2) a R$ 65,00: a R2 barra, porque depois da comissão a loja receberia menos que o custo.
2. Venda 1 unidade pelo Mercado Livre a R$ 109,90: passa, e o estoque cai para 4.
3. Venda 1 unidade pelo Balcão (canal 1) a R$ 99,90: o estoque cai para 3.
4. Venda 2 unidades pela Shopee (canal 3) a R$ 99,90: a R3 barra, porque a Shopee não vende as últimas 2.
5. Venda 4 unidades pelo Balcão a R$ 99,90: a R1 barra, porque só há 3.

### Comandos do dia a dia

Todos rodam na pasta do projeto.

| Para | Comando |
|---|---|
| Ver se está tudo no ar | `docker compose ps` |
| Acompanhar o log da API (cada requisição aparece aqui) | `docker compose logs -f api` (sai com `Ctrl+C`) |
| Parar tudo, guardando os dados | `docker compose stop` |
| Ligar de novo | `docker compose start` |
| Apagar o banco e começar do zero | `docker compose down -v` e depois `docker compose up -d --build` |

### Se algo der errado

| O que aparece | O que fazer |
|---|---|
| `error during connect` ou `cannot find the file specified` com `dockerDesktopLinuxEngine` | O Docker Desktop está fechado. Abra, espere o **Engine running** e rode o comando de novo |
| `port is already allocated` ou `address already in use` | Outro programa está usando a porta 8080 ou a 5439. Veja quem é com `docker ps` e pare o outro container, ou feche o programa |
| O Swagger UI não abre logo depois do comando | A API só sobe depois que o banco fica pronto. Espere alguns segundos e confira com `docker compose ps`; se o `syncvault-api` não estiver `Up`, `docker compose logs api` mostra o motivo |

### Para desenvolver: a API direto na máquina

Quem vai mexer no código roda a API com o Go, e só o banco no Docker. Pré-requisito a mais: [Go](https://go.dev/dl/) 1.21 ou mais novo (o projeto pede o 1.27; com uma versão mais antiga, o próprio Go baixa a 1.27 sozinho na primeira vez).

```bash
docker compose up -d postgres   # só o banco, na porta 5439
go run .                        # aplica as migrations e sobe a API na porta 8080
```

O `go run` tambem le o `.env`, entao usa o mesmo banco e o mesmo segredo do Docker. Se a API do Docker estiver ligada, ela ocupa a porta 8080: pare antes com `docker compose stop api`. No Windows, o firewall pode perguntar se permite o acesso do `go run`: pode permitir na rede privada.

Quem mudar os comentários `@` de uma rota precisa gerar o Swagger de novo:

```bash
go install github.com/swaggo/swag/cmd/swag@v1.16.6
swag init -g internal/config/swagger.go -o swagger --parseInternal --outputTypes go,json
```

## Situação do projeto

| Parte | Situação |
|---|---|
| Desenho | Completo: problema e regras neste README, modelo e contrato em `docs/` |
| Estrutura | As 3 entidades têm migration, entidade, Repository, DTOs, Mapper, Service e Controller |
| API e regras | CRUD completo de produtos, canais e vendas, e venda com R1, R2 e R3 implementadas e testadas, inclusive com vendas simultâneas e na alteracao da venda |
| Listagens | Paginacao, ordenacao e filtros opcionais nas tres listagens |
| Erros | Todo `400`, `401`, `403` e `404` sai no formato `ErroDTO`, montado em um lugar só pelo `TratarErros` |
| Autenticacao | Login com token JWT, rotas de escrita protegidas por token e senha guardada so como hash |
| Configuracao | Arquivo `.env` no repositorio, com os valores locais de desenvolvimento |

Todas as rotas do contrato funcionam.

## Documentação

| Documento | O que tem |
|---|---|
| [Modelo de domínio](docs/modelo-de-dominio.md) | Entidades, relacionamentos, diagrama das tabelas, migrations |
| [Contrato da API](docs/contrato-da-api.md) | Todas as rotas, os DTOs, exemplos de JSON e erros |
| [O caminho de uma venda](docs/caminho-de-uma-venda.md) | `POST /vendas` classe por classe, em diagrama, e onde cada pedido é barrado |
| [Autoavaliação](docs/autoavaliacao.md) | Os critérios da revisão do código, marcados pelo grupo |
