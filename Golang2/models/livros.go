package models

import (
	"errors"
	"strings"
)

type Livro struct {
	ID        uint64 `json:"id,omitempty"`
	Titulo    string `json:"titulo,omitempty"`
	Autor     string `json:"autor,omitempty"`
	Descricao string `json:"descricao,omitempty"`
	Imagem    string `json:"imagem,omitempty"`
	UsuarioID uint64 `json:"usuarioId,omitempty"` // Para vincular ao user
}

func (l *Livro) Prepare() error {
	if err := l.validate(); err != nil {
		return err
	}
	l.format()
	return nil
}

func (l *Livro) validate() error {
	if l.Titulo == "" {
		return errors.New("o título do livro é obrigatório")
	}
	// Adicione outras validações se necessário
	return nil
}

func (l *Livro) format() {
	l.Titulo = strings.TrimSpace(l.Titulo)
	l.Autor = strings.TrimSpace(l.Autor)
	l.Descricao = strings.TrimSpace(l.Descricao)
}