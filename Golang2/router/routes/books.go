package routes

import (
	"Golang/controller"
	"Golang/middlewares"
	"net/http"
)

var booksRoutes = []Route{
	{
		// Rota existente para buscar no Google Books
		URI:    "/books/search", 
		Method: http.MethodGet,
		Func:   middlewares.Autenticar(controller.HandleSearch),
	},
	{
		// Salvar um livro na biblioteca do usuário
		URI:    "/livros",
		Method: http.MethodPost,
		Func:   middlewares.Autenticar(controller.CreateLivro),
	},
	{
		// Listar livros do usuário logado
		URI:    "/livros",
		Method: http.MethodGet,
		Func:   middlewares.Autenticar(controller.BuscarLivrosUsuario),
	},
	{
		// Atualizar um livro
		URI:    "/livros/{livroID}",
		Method: http.MethodPut,
		Func:   middlewares.Autenticar(controller.AtualizarLivro),
	},
	{
		// Deletar um livro
		URI:    "/livros/{livroID}",
		Method: http.MethodDelete,
		Func:   middlewares.Autenticar(controller.DeletarLivro),
	},
}
