package main

import (
	"log"

	"syncvault/internal/config"
	"syncvault/internal/controller"
	"syncvault/internal/mapper"
	"syncvault/internal/middleware"
	"syncvault/internal/model"
	"syncvault/internal/repository"
	"syncvault/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	config.CarregarEnv(".env")

	db, err := config.ConectarBanco()
	if err != nil {
		log.Fatal("não conectou no banco: ", err)
	}

	err = config.RodarMigrations()
	if err != nil {
		log.Fatal("não rodou as migrations: ", err)
	}

	err = config.ValidarEntidades(db, &model.Produto{}, &model.Canal{}, &model.Venda{}, &model.Usuario{})
	if err != nil {
		log.Fatal("entidade não bate com o banco: ", err)
	}

	// Liga as camadas de cada entidade pelo construtor, de baixo para cima:
	// Repository e Mapper, depois Service, depois Controller.
	produtoRepository := repository.NovoProdutoRepository(db)
	canalRepository := repository.NovoCanalRepository(db)
	vendaRepository := repository.NovoVendaRepository(db)
	usuarioRepository := repository.NovoUsuarioRepository(db)

	produtoMapper := mapper.NovoProdutoMapper()
	canalMapper := mapper.NovoCanalMapper()
	vendaMapper := mapper.NovoVendaMapper(produtoMapper, canalMapper)

	produtoService := service.NovoProdutoService(produtoRepository, produtoMapper)
	canalService := service.NovoCanalService(canalRepository, canalMapper)
	vendaService := service.NovoVendaService(vendaRepository, produtoRepository, canalRepository, vendaMapper)
	tokenService := service.NovoTokenService(config.SegredoDoToken(), config.ValidadeDoToken)
	authService := service.NovoAuthService(usuarioRepository, tokenService)

	produtoController := controller.NovoProdutoController(produtoService)
	canalController := controller.NovoCanalController(canalService)
	vendaController := controller.NovoVendaController(vendaService)
	authController := controller.NovoAuthController(authService)

	r := gin.Default()
	r.Use(controller.TratarErros())
	config.RegistrarSwagger(r)

	authController.RegistrarRotas(r)

	autenticar := middleware.Autenticar(tokenService)
	soLojista := []gin.HandlerFunc{autenticar, middleware.ExigirPapel(model.PapelLojista)}
	lojistaOuVendedor := []gin.HandlerFunc{autenticar, middleware.ExigirPapel(model.PapelLojista, model.PapelVendedor)}
	produtoController.RegistrarRotas(r, soLojista...)
	canalController.RegistrarRotas(r, soLojista...)
	vendaController.RegistrarRotas(r, lojistaOuVendedor, soLojista)

	log.Println("SyncVault no ar: http://localhost:8080/swagger/index.html")
	err = r.Run(":8080")
	if err != nil {
		log.Fatal("a API não subiu na porta 8080 (ela já está em uso?): ", err)
	}
}
