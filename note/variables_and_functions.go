package main

import (
	"fmt"
	"math"
)

const inflationRate = 2.5

// basic variables
func main() {

	var revenue float64
	var expenses float64
	var taxRate float64

	getUserInput("Revenue: ", &revenue)
	getUserInput("Expense: ", &expenses)
	getUserInput("Tax rate: ", &taxRate)

	fv, rfv := calculateFutureValues(23435, 435, 5)
	outputText("fv", fv)
	outputText("rfv", rfv)

	earningsBeforeTax, profit, ratio := calculateFinancial(revenue, expenses, taxRate)
	outputText("EBT", earningsBeforeTax)
	outputText("Profit", profit)
	outputText("Ratio", ratio)

}

// basic function
func outputText(name string, val float64) {
	formattedValue := fmt.Sprintf("%.2f", val)
	fmt.Println(name, ": ", formattedValue)
}

func calculateFinancial(revenue, expenses, taxRate float64) (float64, float64, float64) {
	earningsBeforeTax := revenue - expenses
	profit := earningsBeforeTax * (1 - taxRate/100)
	ratio := earningsBeforeTax / profit
	return earningsBeforeTax, profit, ratio
}

func calculateFutureValues(investmentAmount, expectedReturnRate, years float64) (fv, rfv float64) {
	fv = investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	rfv = fv / math.Pow(1+inflationRate/100, years)
	return fv, rfv
}

func getUserInput(message string, val *float64) {
	fmt.Print(message)
	fmt.Scan(val)
}
