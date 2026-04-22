# 🧠 Quiz de Tecnologia — Primeiro Contato com Go

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Status](https://img.shields.io/badge/Status-Concluído-brightgreen?style=for-the-badge)
![License](https://img.shields.io/badge/License-MIT-yellow?style=for-the-badge)

> Projeto desenvolvido como **primeiro contato com a linguagem Go**, explorando os principais comandos e conceitos da linguagem por meio de um quiz interativo sobre tecnologia.

---

## 🎯 Objetivo

Este projeto tem como objetivo introduzir os fundamentos da linguagem Go (Golang) de forma prática, construindo um quiz de perguntas e respostas sobre o universo da tecnologia. Durante o desenvolvimento, foram explorados:

- Estruturas de dados com `structs`
- Leitura e escrita no terminal com `fmt` e `bufio`
- Manipulação de arquivos CSV com `encoding/csv`
- Controle de fluxo com `for`, `if/else`
- Organização de código com `funções` e `métodos`
- Uso de `módulos` com `go.mod`

---

## 🖥️ Demonstração

```
Seja bem vindo(a) ao quiz
Escreva seu nome: Lucas
Vamos ao jogo Lucas

1. O que significa a sigla 'IA' no contexto tecnológico?
[1] Inteligência Artificial
[2] Interface Avançada
[3] Integração Automatizada

Sua resposta: 1
✅ Parabéns, você acertou! (+10 pontos)
--------------------------------------------------
```

---

## 📁 Estrutura do Projeto

```
Projeto-GO/
├── main.go       # Arquivo principal com toda a lógica do jogo
├── quiz.csv      # Banco de perguntas e respostas
└── go.mod        # Módulo Go do projeto
```

---

## 🚀 Como Executar

### Pré-requisitos

- [Go](https://golang.org/dl/) instalado (versão 1.18 ou superior)

### Passo a passo

```bash
# Clone o repositório
git clone https://github.com/seu-usuario/quiz-go.git

# Entre na pasta do projeto
cd quiz-go/Projeto-GO

# Execute o projeto
go run main.go
```

---

## 📚 Conceitos de Go Aprendidos

| Conceito | Descrição |
|---|---|
| `structs` | Modelagem de dados (Gamestate, Question) |
| `methods` | Funções associadas a structs (`init`, `Run`, `ProcessCSV`) |
| `bufio` | Leitura de input do usuário no terminal |
| `encoding/csv` | Leitura de arquivos CSV |
| `strconv` | Conversão de tipos (string → int) |
| `strings` | Manipulação de strings (`TrimSpace`) |
| `os` | Abertura de arquivos do sistema |

---

## 🛠️ Tecnologias Utilizadas

- **[Go (Golang)](https://golang.org/)** — Linguagem principal
- **CSV** — Armazenamento das perguntas do quiz

---

## 👨‍💻 Autor

Feito com 💙 por **Lucas**

[![GitHub](https://img.shields.io/badge/GitHub-seu--usuario-181717?style=flat&logo=github)](https://github.com/seu-usuario)

---

## 📝 Licença

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para mais detalhes.
