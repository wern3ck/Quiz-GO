package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Question struct {
	Text    string
	Options []string
	Answer  int
}

type Gamestate struct {
	Name      string
	Points    int
	Questions []Question
}

func (g *Gamestate) init() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Seja bem vindo(a) ao quiz Escreva seu nome: ")
	name, err := reader.ReadString('\n')
	if err != nil {
		panic("Erro ao ler a string")
	}
	g.Name = strings.TrimSpace(name)
	fmt.Printf("Vamos ao jogo %s\n", g.Name)
}

func (g *Gamestate) ProcessCSV() {
	f, err := os.Open("quiz.csv")
	if err != nil {
		panic("erro ao ler arquivo")
	}
	defer f.Close()

	reader := csv.NewReader(f)
	reader.Comma = ';'
	records, err := reader.ReadAll()
	if err != nil {
		panic("Erro ao ler csv")
	}

	for index, record := range records {
		if index == 0 || len(record) < 11 {
			continue
		}
		correctAnswer, err := toInt(strings.TrimSpace(record[10]))
		if err != nil {
			continue
		}

		var options []string
		for _, opt := range record[2:7] {
			if strings.TrimSpace(opt) != "" {
				options = append(options, strings.TrimSpace(opt))
			}
		}

		g.Questions = append(g.Questions, Question{
			Text:    record[1],
			Options: options,
			Answer:  correctAnswer,
		})
	}
}

func (g *Gamestate) Run() {
	for index, question := range g.Questions {
		fmt.Printf("\033[33m %d. %s \033[0m\n", index+1, question.Text)

		for j, option := range question.Options {
			fmt.Printf("[%d] %s\n", j+1, option)
		}

		fmt.Println("Digite a alternativa:")

		var answer int
		var err error
		for {
			reader := bufio.NewReader(os.Stdin)
			read, _ := reader.ReadString('\n')
			answer, err = toInt(strings.TrimSpace(read))
			if err != nil {
				fmt.Println(err.Error())
				continue
			}
			break
		}

		if answer == question.Answer {
			fmt.Println("Parabéns você acertou!")
			g.Points += 10
		} else {
			fmt.Println("Ops! Errou! Vamos para a próxima...")
			fmt.Println("----------------------------------------")
		}
	}
}

func main() {
	game := &Gamestate{}
	game.init()
	game.ProcessCSV()
	game.Run()
	fmt.Printf("Fim de jogo, você fez %d pontos\n", game.Points)
}

func toInt(s string) (int, error) {
	i, err := strconv.Atoi(s)
	if err != nil {
		return 0, errors.New("Não é permitido caractere diferente de número, digite um novo número.")
	}
	return i, nil
}