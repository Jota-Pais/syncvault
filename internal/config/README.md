# config: configuração da aplicação

O que não pertence a nenhuma entidade. O `main.go` chama estas funções, nesta ordem, antes de a API começar a responder:

| Arquivo | Função | O que faz | Em Java seria |
|---|---|---|---|
| `env.go` | `CarregarEnv` | Le o `.env` da raiz quando a API roda com `go run`. Variavel que ja existe no ambiente vale mais | O Spring lendo o `application.properties` |
| `database.go` | `ConectarBanco` | Abre a conexão com o PostgreSQL. Usa a variável `DATABASE_URL` quando ela existe (a API no Docker, onde o banco se chama `postgres`), senão o banco local na porta 5439 | `spring.datasource.*` no `application.properties` |
| `migrations.go` | `RodarMigrations` | Aplica as migrations de `migrations/` que ainda não rodaram | O Flyway subindo junto com a aplicação |
| `validar_entidades.go` | `ValidarEntidades` | Confere se cada struct de `model` bate com a sua tabela; se não bater, a API não sobe e o erro diz qual coluna falta | `spring.jpa.hibernate.ddl-auto=validate` |
| `swagger.go` | `RegistrarSwagger` | Publica o Swagger UI em `/swagger/index.html` | `OpenApiConfig` e o springdoc |
| `seguranca.go` | `SegredoDoToken` | Le o `JWT_SECRET`, o segredo que assina o token | `jwt.secret` no `application.properties` |

Os dados do banco (banco, usuário e senha `projeto`) e o segredo do token ficam no `.env` da raiz. O `docker-compose.yml` le o mesmo arquivo: mudou la, muda para os dois.
