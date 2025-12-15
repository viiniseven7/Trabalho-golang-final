package controller

import (
	"Golang/auth"
	"Golang/banco"
	"Golang/models"
	"Golang/repository"
	"Golang/responses"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// CreateLivro adiciona um livro à biblioteca do usuário logado
func CreateLivro(w http.ResponseWriter, r *http.Request) {
	usuarioID, err := auth.ExtrairUsuarioID(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	corpoRequest, _ := io.ReadAll(r.Body)
	var livro models.Livro
	if err = json.Unmarshal(corpoRequest, &livro); err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	livro.UsuarioID = usuarioID

	if err = livro.Prepare(); err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	db, err := banco.Conectar()
	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repositorio := repository.NewLivrosRepository(db)
	livroCriadoID, err := repositorio.Criar(livro)
	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusCreated, map[string]uint64{"id": livroCriadoID})
}

// BuscarLivrosUsuario lista os livros do usuário logado
func BuscarLivrosUsuario(w http.ResponseWriter, r *http.Request) {
	usuarioID, err := auth.ExtrairUsuarioID(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	db, err := banco.Conectar()
	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repositorio := repository.NewLivrosRepository(db)
	livros, err := repositorio.BuscarPorUsuario(usuarioID)
	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusOK, livros)
}

// AtualizarLivro edita um livro (apenas se pertencer ao usuário logado)
func AtualizarLivro(w http.ResponseWriter, r *http.Request) {
	usuarioID, err := auth.ExtrairUsuarioID(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	parametros := mux.Vars(r)
	livroID, err := strconv.ParseUint(parametros["livroID"], 10, 64)
	if err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	db, err := banco.Conectar()
	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repositorio := repository.NewLivrosRepository(db)
	
	// Verificar se o livro pertence ao usuário
	livroSalvo, err := repositorio.BuscarPorID(livroID)
	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}
	if livroSalvo.UsuarioID != usuarioID {
		responses.Err(w, http.StatusForbidden,  err) // Ou "não autorizado a alterar este livro"
		return
	}

	corpoRequest, _ := io.ReadAll(r.Body)
	var livro models.Livro
	if err = json.Unmarshal(corpoRequest, &livro); err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	if err = livro.Prepare(); err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	if err = repositorio.Atualizar(livroID, livro); err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusNoContent, nil)
}

// DeletarLivro remove um livro
func DeletarLivro(w http.ResponseWriter, r *http.Request) {
	usuarioID, err := auth.ExtrairUsuarioID(r)
	if err != nil {
		responses.Err(w, http.StatusUnauthorized, err)
		return
	}

	parametros := mux.Vars(r)
	livroID, err := strconv.ParseUint(parametros["livroID"], 10, 64)
	if err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	db, err := banco.Conectar()
	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}
	defer db.Close()

	repositorio := repository.NewLivrosRepository(db)

	livroSalvo, err := repositorio.BuscarPorID(livroID)
	if err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}
	if livroSalvo.UsuarioID != usuarioID {
		responses.Err(w, http.StatusForbidden, err)
		return
	}

	if err = repositorio.Deletar(livroID); err != nil {
		responses.Err(w, http.StatusInternalServerError, err)
		return
	}

	responses.JSON(w, http.StatusNoContent, nil)
}