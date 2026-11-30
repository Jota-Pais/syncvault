# dto: o JSON que entra e o que sai

Um DTO descreve o formato do JSON de uma rota. É o que o cliente da API enxerga; a entidade fica escondida atrás dele.

Cada entidade tem um arquivo com os seus dois DTOs. Em Java seriam dois `record`; em Go são duas `struct`.

| DTO | Para que serve | Exemplo |
|---|---|---|
| `...RequestDTO` | O que o cliente pode enviar. As validações ficam nas tags `binding` (`required`, `gt=0`, `max=255`...), conferidas pelo Gin | `ProdutoRequestDTO` |
| `...ResponseDTO` | O que a API devolve. Inclui o `id` e os campos que a API calcula, como o `recebidoCentavos` da venda | `ProdutoResponseDTO` |

- A tag `json` dá o nome do campo no JSON (`custoCentavos`); a tag `example` aparece no Swagger.
- Nenhuma tag `gorm` aqui, e nenhuma entidade como campo de um DTO.
- Relacionamento entra como id (`"produtoId": 1`) e sai como objeto (`"produto": {...}`).
- Campo numérico em que zero é válido, como o estoque, é ponteiro (`*int`): assim dá para separar "não veio" de "veio zero".

| Arquivo | DTOs |
|---|---|
| `produto_dto.go` | `ProdutoRequestDTO`, `ProdutoResponseDTO` e `ProdutoFiltroDTO` |
| `canal_dto.go` | `CanalRequestDTO`, `CanalResponseDTO` e `CanalFiltroDTO` |
| `venda_dto.go` | `VendaRequestDTO`, `VendaResponseDTO` e `VendaFiltroDTO` |
| `pagina_dto.go` | `PaginacaoDTO` (`page`, `size` e `sort` da query) e `PaginaDTO`, a pagina no formato do Spring |
| `auth_dto.go` | `LoginRequestDTO`, `TokenResponseDTO` e `UsuarioResponseDTO` |
| `erro.go` | `ErroDTO` e `CampoErroDTO`, o formato único de erro, e `NovoErro`, que monta um erro com a lista `campos` vazia |
