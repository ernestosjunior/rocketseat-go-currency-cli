package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Data struct {
	Rates map[string]float64 `json:"rates"`
}

func HowToUse() {
	fmt.Println("\nComo usar:")
	fmt.Println("./convert <valor_em_brl> <moeda_destino>")
}

func main() {
	const ratesFile = "rates.json"

	data, err := os.ReadFile(ratesFile)
	if err != nil {
		fmt.Println("Arquivo rates.json não encontrado.")
		return
	}

	var d Data

	err = json.Unmarshal(data, &d)
	if err != nil {
		fmt.Println("Erro ao ler o arquivo de cotações.")
		return
	}

	rates := d.Rates

	args := os.Args[1:]

	if len(args) == 0 || len(args) < 2 {
		fmt.Println("Informe o valor e a moeda de destino.")
		HowToUse()
		return
	}

	value_brl, err := strconv.ParseFloat(args[0], 64)

	if err != nil {
		fmt.Println("Valor inválido.")
		return
	}

	coin_destination := strings.ToUpper(args[1])

	rate, ok := rates[coin_destination]

	if !ok {
		fmt.Println("Moeda não suportada.")
		return
	}

	fmt.Printf("%.2f\n", value_brl*rate)
}
