package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
)

type Rate struct {
	Base  string             `json:"base"`
	Date  string             `json:"date"`
	Rates map[string]float64 `json:"rates"`
}

func check(e error) {
	if e != nil {
		fmt.Printf("erro: %s\n", e.Error())
		os.Exit(0)
	}
}

var rates Rate

func main() {
	file, err := FileOpener("rates.json")
	check(err)
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&rates)
	check(err)

	amount, currency, err := ArgReader()
	check(err)

	total, err := Calculator(amount, currency)
	check(err)

	fmt.Printf("%.2f\n", total)
}

func Calculator(amount float64, currency string) (float64, error) {
	currencyRate, ok := rates.Rates[currency]
	if !ok {
		return 0, errors.New("moeda não encontrada")
	}

	return currencyRate * amount, nil
}

func FileOpener(path string) (*os.File, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	return file, nil
}

func ArgReader() (float64, string, error) {
	var NotEnoughArgs = errors.New("o programa não recebeu dois valores de entrada")
	args := os.Args[1:]
	if len(args) < 2 {
		return 0, "", NotEnoughArgs
	}

	amountStr := args[0]
	currency := args[1]
	amount, err := strconv.ParseFloat(amountStr, 64)

	return amount, currency, err
}
