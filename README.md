
📘 Manual de Utilização da API - Go Books
Esta API permite o gerenciamento de utilizadores e a busca de livros integrada com o Google Books. O sistema utiliza autenticação via JWT (JSON Web Token) para proteger rotas sensíveis.


Base URL: http://localhost:8080

🔐 1. Autenticação
Para acessar as rotas protegidas (como a busca de livros), é necessário obter um Token.
Fazer Login
Gera um token de acesso válido por 6 horas.
Endpoint: /login
Método: POST
Corpo da Requisição (JSON):
JSON
{
  "email": "seuemail@gmail.com",
  "password": "suasenha123"
}


Resposta (Sucesso - 200 OK):
Retorna uma string contendo o Token JWT. Ela será o validador do id ao realizar ações.

📚 2. Livros (Rota Protegida)
Esta rota consulta a API do Google Books e retorna uma lista, Requer Autenticação.

Buscar Livros
Endpoint: /books
Método: GET
Parâmetros (Query Params):-> q: O termo a ser pesquisado (ex: nome do livro ou autor).
Headers Obrigatórios: -> Authorization: Bearer <SEU_TOKEN_AQUI> (texto recebido ao fazer o login)
Exemplo de URL:
http://localhost:8080/books?q= golang
Resposta (Sucesso - 200 OK):
JSON
[
  {
    "titulo": "The Go Programming Language",
    "autores": [ "Alan A. A. Donovan" ,  "Brian W. Kernighan" ],
    "descricao": "Resource for learning Go...",
    "imagem": "http://books.google.com/..."
  },
 
]

Erros Comuns:
401 Unauthorized: Token inválido, expirado ou ausente.
400 Bad Request: Falta o parâmetro ?q= na URL.

👤 3. Gerenciamento de Usuários
Endpoints para criar e gerir os utilizadores do sistema.
Criar Usuário (Cadastro)
Endpoint: /users
Método: POST
Corpo da Requisição (JSON):
JSON
{
  "nome": "João da Silva",
  "email": "joao@gmail.com",
  "password": "senhaForte123",
  "cpf": "12345678900"
}
Resposta: 201 Created com o ID do usuário criado.

Listar Todos os Usuários
Endpoint: /users
Método: GET
Resposta: Lista JSON com todos os usuários (sem a senha).

Buscar Usuário por ID
Endpoint: /users/{userID}
Método: GET
Exemplo: /users/1

Atualizar Usuário
Endpoint: /users/{userID}
Método: PUT
Corpo da Requisição (JSON):
JSON
{
  "nome": "João Silva Editado",
  "email": "joao.novo@gmail.com"
}


(Nota: Apenas Nome e Email são atualizados nesta rota)
Deletar Usuário
Endpoint: /users/{userID}
Método: DELETE
Resposta: 204 No Content

⚙️ Configuração e Execução
Pré-requisitos
Banco de Dados: MySQL rodando na porta 3306.
Schema: É necessário criar o banco bancogo e a tabela users.
Como Rodar
No terminal, dentro da pasta do projeto:
Bash
go mod tidy  # Para baixar as dependências
go run main.go

O servidor iniciará em Listening on :8080.
1. Preparação (Antes de abrir o Postman)
Certifique-se de que:
O seu banco de dados MySQL está rodando e você criou a tabela livros (com o comando SQL que passei anteriormente).
O servidor Go foi reiniciado para pegar as alterações no código (go run main.go).

2. Autenticação (Passo Obrigatório)
Você não consegue criar ou ver livros sem saber "quem" é você.
Rota: POST http://localhost:8080/login
Body (JSON):
JSON
{
  "email": "seuemail@gmail.com",
  "password": "suasenha123"
}


Ação: Copie o Token que será retornado na resposta. Você vai precisar dele para todos os próximos passos.

3. Criar um Livro (POST)
Vamos salvar um livro na sua biblioteca pessoal.
Método: POST
URL: http://localhost:8080/livros
Headers (Cabeçalhos):
KEY: Authorization
VALUE: Bearer SEU_TOKEN_AQUI (Cole o token que copiou no passo 2, mantendo a palavra "Bearer " e um espaço antes).
Body (JSON):
Selecione a opção "raw" e "JSON" no Postman.
JSON
{
  "titulo": "O Senhor dos Anéis",
  "autor": "J.R.R. Tolkien",
  "descricao": "Um livro sobre um anel e hobbits.",
  "imagem": "https://exemplo.com/capa.jpg"
}


Enviar: Se der certo, retornará status 201 Created.

4. Listar Seus Livros (GET)
Ver todos os livros que você salvou.
Método: GET
URL: http://localhost:8080/livros
Headers:
Authorization: Bearer SEU_TOKEN_AQUI
Enviar: Retornará uma lista JSON com os livros vinculados ao seu usuário.
Nota: Anote o ID de um dos livros retornados para testar a edição e exclusão.

5. Editar um Livro (PUT)
Corrigir ou alterar informações de um livro específico.
Método: PUT
URL: http://localhost:8080/livros/{ID_DO_LIVRO}
Exemplo: http://localhost:8080/livros/1
Headers:
Authorization: Bearer SEU_TOKEN_AQUI
Body (JSON):
JSON
{
  "titulo": "O Senhor dos Anéis: A Sociedade do Anel",
  "autor": "J.R.R. Tolkien",
  "descricao": "Edição estendida."
}


Enviar: Deve retornar status 204 No Content (sem corpo de resposta, mas indicando sucesso).

6. Deletar um Livro (DELETE)
Remover um livro da sua biblioteca.
Método: DELETE
URL: http://localhost:8080/livros/{ID_DO_LIVRO}
Exemplo: http://localhost:8080/livros/1
Headers:
Authorization: Bearer SEU_TOKEN_AQUI
Enviar: Deve retornar status 204 No Content.
Dicas de Erros Comuns:
401 Unauthorized: Esqueceu de colocar o Token no Header ou ele expirou (dura 6 horas).
403 Forbidden (se implementado) ou 404: Tentar editar/deletar um livro que não foi criado pelo usuário logado (se você criou o livro com o Usuário A, o Usuário B não pode mexer nele).
500 Internal Server Error: Geralmente erro de conexão com o banco ou a tabela livros não foi criada.

