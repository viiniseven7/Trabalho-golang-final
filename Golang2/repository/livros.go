package repository

import (
	"Golang/models"
	"database/sql"
)

type livros struct {
	db *sql.DB
}

func NewLivrosRepository(db *sql.DB) *livros {
	return &livros{db}
}

// Criar insere um livro no banco de dados
func (repositorio livros) Criar(livro models.Livro) (uint64, error) {
	statement, err := repositorio.db.Prepare(
		"INSERT INTO livros (titulo, autor, descricao, imagem, usuario_id) VALUES (?, ?, ?, ?, ?)",
	)
	if err != nil {
		return 0, err
	}
	defer statement.Close()

	resultado, err := statement.Exec(livro.Titulo, livro.Autor, livro.Descricao, livro.Imagem, livro.UsuarioID)
	if err != nil {
		return 0, err
	}

	ultimoIDInserido, err := resultado.LastInsertId()
	if err != nil {
		return 0, err
	}

	return uint64(ultimoIDInserido), nil
}

// BuscarPorUsuario traz todos os livros de um usuário específico
func (repositorio livros) BuscarPorUsuario(usuarioID uint64) ([]models.Livro, error) {
	linhas, err := repositorio.db.Query("SELECT id, titulo, autor, descricao, imagem, usuario_id FROM livros WHERE usuario_id = ?", usuarioID)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()

	var livros []models.Livro

	for linhas.Next() {
		var livro models.Livro
		if err = linhas.Scan(&livro.ID, &livro.Titulo, &livro.Autor, &livro.Descricao, &livro.Imagem, &livro.UsuarioID); err != nil {
			return nil, err
		}
		livros = append(livros, livro)
	}

	return livros, nil
}

// BuscarPorID traz um livro pelo seu ID (útil para verificar se o livro pertence ao usuário antes de editar/deletar)
func (repositorio livros) BuscarPorID(livroID uint64) (models.Livro, error) {
	linha, err := repositorio.db.Query("SELECT id, titulo, autor, descricao, imagem, usuario_id FROM livros WHERE id = ?", livroID)
	if err != nil {
		return models.Livro{}, err
	}
	defer linha.Close()

	var livro models.Livro

	if linha.Next() {
		if err = linha.Scan(&livro.ID, &livro.Titulo, &livro.Autor, &livro.Descricao, &livro.Imagem, &livro.UsuarioID); err != nil {
			return models.Livro{}, err
		}
	}

	return livro, nil
}

// Atualizar altera as informações de um livro
func (repositorio livros) Atualizar(livroID uint64, livro models.Livro) error {
	statement, err := repositorio.db.Prepare("UPDATE livros SET titulo = ?, autor = ?, descricao = ? WHERE id = ?")
	if err != nil {
		return err
	}
	defer statement.Close()

	if _, err = statement.Exec(livro.Titulo, livro.Autor, livro.Descricao, livroID); err != nil {
		return err
	}

	return nil
}

// Deletar remove um livro do banco
func (repositorio livros) Deletar(livroID uint64) error {
	statement, err := repositorio.db.Prepare("DELETE FROM livros WHERE id = ?")
	if err != nil {
		return err
	}
	defer statement.Close()

	if _, err = statement.Exec(livroID); err != nil {
		return err
	}

	return nil
}