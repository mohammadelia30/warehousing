package main

import "github.com/fatih/color"

var Products = map[string]int{
	"apple":      100,
	"banana":     50,
	"orange":     30,
	"grape":      5,
	"watermelon": 0,
}

func main() {
	for product, amount := range Products {
		CheckStatus(amount, product)
	}
}

func CheckStatus(amount int, product string) {
	switch {
	case amount >= 50:
		color.Green("the %s status is good\n", product)
	case amount >= 10 && amount < 50:
		color.Blue("the %s status is normal\n", product)
	case amount < 10 && amount > 0:
		color.Yellow("the %s status is low\n", product)
	default:
		color.Red("the %s status is unknown\n", product)
	}
}
