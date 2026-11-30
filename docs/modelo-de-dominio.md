# Modelo de domínio

O SyncVault guarda um estoque só para todos os canais onde a loja vende (balcão, Mercado Livre, Shopee...). Cada venda informa o canal e o preço praticado ali, e desconta do mesmo estoque.

Duas convenções valem para todas as tabelas:

- **Dinheiro em centavos, como número inteiro.** R$ 49,90 é guardado como `4990`. Número com casas decimais erra conta de dinheiro (`0,1 + 0,2` dá `0,30000000000000004`), e inteiro não erra. Por isso as colunas de valor terminam em `_centavos`.
- **Percentual como número inteiro.** `16` quer dizer 16%.

## Entidades

Uma tabela por entidade. A coluna **Regra** é o que vira `NOT NULL`, `CHECK` ou validação no DTO.

### Produto

Um item à venda, com um estoque só para todos os canais.

| Atributo | Tipo Go | Coluna | Obrigatório | Regra |
|---|---|---|---|---|
| `ID` | `int64` | `id` | sim | Gerado pelo banco |
| `Nome` | `string` | `nome` | sim | Até 255 caracteres |
| `CustoCentavos` | `int64` | `custo_centavos` | sim | Maior que zero. Quanto a loja pagou por uma unidade. Entra na conta da R2 |
| `Estoque` | `int` | `estoque` | sim | Zero ou mais. Informado no cadastro; depois disso, só a venda mexe nele (R1 e R3) |

### Canal

Um lugar onde a loja vende: o balcão da loja física ou um marketplace. Canal muda pouco, então os três já nascem cadastrados pela migration 4 e não existe rota para criar canal:

| Canal | Taxa | Estoque de segurança |
|---|---|---|
| Balcão | 0% | 0 |
| Mercado Livre | 16% | 2 |
| Shopee | 20% | 2 |

| Atributo | Tipo Go | Coluna | Obrigatório | Regra |
|---|---|---|---|---|
| `ID` | `int64` | `id` | sim | Gerado pelo banco |
| `Nome` | `string` | `nome` | sim | Até 100 caracteres |
| `TaxaPercentual` | `int` | `taxa_percentual` | sim | De 0 a 100. A comissão que o canal fica de cada venda. No balcão é 0. Entra na conta da R2 |
| `EstoqueSeguranca` | `int` | `estoque_seguranca` | sim | Zero ou mais. Quantas unidades este canal não pode vender, porque o marketplace atualiza o estoque com atraso (R3). No balcão é 0 |

### Venda

A venda de um produto, registrada por um canal.

| Atributo | Tipo Go | Coluna | Obrigatório | Regra |
|---|---|---|---|---|
| `ID` | `int64` | `id` | sim | Gerado pelo banco |
| `ProdutoID` | `int64` | `produto_id` | sim | O produto precisa existir |
| `CanalID` | `int64` | `canal_id` | sim | O canal precisa existir |
| `Quantidade` | `int` | `quantidade` | sim | Maior que zero. Não pode passar do estoque (R1) nem invadir o estoque de segurança do canal (R3) |
| `PrecoUnitarioCentavos` | `int64` | `preco_unitario_centavos` | sim | Maior que zero. O preço praticado neste canal; descontada a taxa, não pode ficar abaixo do custo (R2) |
| `VendidaEm` | `time.Time` | `vendida_em` | sim | A API preenche com o momento da venda; o cliente não envia |

### Usuário

Quem entra no sistema (carta C4, Guardião). O papel diz o que a pessoa pode fazer: o **lojista** cadastra produtos e registra vendas; o **vendedor** só registra vendas. Não existe rota para criar usuário: os dois de teste nascem na migration 6.

| E-mail | Senha | Papel |
|---|---|---|
| `lojista@syncvault.local` | `lojista123` | LOJISTA |
| `vendedor@syncvault.local` | `vendedor123` | VENDEDOR |

| Atributo | Tipo Go | Coluna | Obrigatório | Regra |
|---|---|---|---|---|
| `ID` | `int64` | `id` | sim | Gerado pelo banco |
| `Nome` | `string` | `nome` | sim | Até 100 caracteres |
| `Email` | `string` | `email` | sim | Único: duas contas não podem ter o mesmo e-mail. É o que se digita no login |
| `SenhaHash` | `string` | `senha_hash` | sim | O hash da senha, nunca a senha. Formato `pbkdf2-sha256$600000$<salt>$<hash>`, gerado por `service.GerarHash` |
| `Papel` | `string` | `papel` | sim | `LOJISTA` ou `VENDEDOR` |

**Como a senha é guardada.** `service/senha.go` usa o PBKDF2 com SHA-256 da biblioteca padrão do Go (`crypto/pbkdf2`), com 600 mil iterações e um salt aleatório de 16 bytes a cada hash. As iterações deixam cada tentativa lenta de propósito, o que torna caro adivinhar senhas a partir de um hash vazado; o salt faz duas pessoas com a mesma senha terem hashes diferentes. Na hora do login, `ConferirSenha` refaz a conta com o salt guardado e compara com `subtle.ConstantTimeCompare`, que leva o mesmo tempo acerte ou erre. Para gerar o hash de uma senha nova: `go run ./cmd/gerar-hash <senha>`.

## Relacionamentos

| De | Para | Tipo | No banco | No código |
|---|---|---|---|---|
| Venda | Produto | muitos para um | `vendas.produto_id` referencia `produtos(id)` | Campo `ProdutoID` na struct `Venda` |
| Venda | Canal | muitos para um | `vendas.canal_id` referencia `canais(id)` | Campo `CanalID` na struct `Venda` |
| Venda | Usuário | muitos para um | `vendas.vendedor_id` referencia `usuarios(id)`: quem registrou a venda, lido do token | Coluna criada pela migration 7, junto com a proteção das rotas |

## Diagrama ER

```mermaid
erDiagram
    PRODUTOS ||--o{ VENDAS : "aparece em"
    CANAIS ||--o{ VENDAS : "registra"
    USUARIOS ||--o{ VENDAS : "vende"

    PRODUTOS {
        bigint id PK
        varchar nome
        bigint custo_centavos
        integer estoque
    }
    CANAIS {
        bigint id PK
        varchar nome
        integer taxa_percentual
        integer estoque_seguranca
    }
    VENDAS {
        bigint id PK
        bigint produto_id FK
        bigint canal_id FK
        bigint vendedor_id FK
        integer quantidade
        bigint preco_unitario_centavos
        timestamptz vendida_em
    }
    USUARIOS {
        bigint id PK
        varchar nome
        varchar email UK
        varchar senha_hash
        varchar papel
    }
```

Como ler: `||--o{` é "um para muitos". Um produto aparece em zero ou várias vendas, e cada venda é de exatamente um produto. O mesmo vale para canal e venda, e para usuário e venda: cada venda guarda quem a registrou.

## Migrations

Ficam em `migrations/`, uma tabela por arquivo, no formato do golang-migrate: `<versão>_<o_que_faz>.up.sql`. A API aplica as que ainda não rodaram quando sobe. A ordem importa: as tabelas que `vendas` referencia nascem antes dela.

| Versão | Arquivo | O que cria |
|---|---|---|
| 1 | `000001_criar_produtos.up.sql` | Tabela `produtos` |
| 2 | `000002_criar_canais.up.sql` | Tabela `canais` |
| 3 | `000003_criar_vendas.up.sql` | Tabela `vendas`, com as duas chaves estrangeiras |
| 4 | `000004_cadastrar_canais.up.sql` | Os três canais da loja: Balcão, Mercado Livre e Shopee |
| 5 | `000005_criar_usuarios.up.sql` | Tabela `usuarios`, com o e-mail único |
| 6 | `000006_cadastrar_usuarios.up.sql` | Os dois usuários de teste: o lojista e o vendedor |
