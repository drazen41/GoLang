package main

import (
	"errors"
	"fmt"
	"os"
)

func writeFinancialsToFile(ebt float64, eba float64, ratio float64) {
	/* var financials = "EBT: " + fmt.Sprint(ebt) + ", "
	financials += "EBA: " + fmt.Sprint(eba) + ", "
	financials += "RATIO: " + fmt.Sprint(ratio) */
	financials := fmt.Sprintf("EBT: %.1f\nProfit: %.1f\nRatio: %.3f\n", ebt, eba, ratio)
	os.WriteFile("financials.txt", []byte(financials), 0644)

}

func profit_calculator() {
	//fmt.Print("Profit")
	var revenue, expanses, tax_rate float64
	/*
		fmt.Print("Revenue: ")
		fmt.Scan(&revenue)
		fmt.Print("Expenses: ")
		fmt.Scan(&expanses)
		fmt.Print("Tax rate: ")
		fmt.Scan(&tax_rate)
	*/
	revenue, expanses, tax_rate, err := getUserInput()
	if err != nil {
		fmt.Println(err)
		return
	}
	/*
		ebt := revenue - expanses
		var eat = ebt - ebt*tax_rate/100
		var ratio = ebt / eat
	*/
	ebt, eat, ratio := calculateFinancials(revenue, expanses, tax_rate)
	writeFinancialsToFile(ebt, eat, ratio)
	fmt.Printf("EBT: %.2f\n", ebt)
	fmt.Printf("EAT: %.2f\n", eat)
	fmt.Printf("Ratio: %.2f\n", ratio)

}
func getUserInput() (float64, float64, float64, error) {
	var revenue float64
	var expanses float64
	var tax_rate float64
	fmt.Print("Revenue: ")

	fmt.Scan(&revenue)
	if revenue <= 0 {
		error := errors.New("Revenue not negative and greaer than 0")
		return revenue, expanses, tax_rate, error
	}
	fmt.Print("Expenses: ")
	fmt.Scan(&expanses)
	if expanses <= 0 {
		error := errors.New("Expanses not negative and greaer than 0")
		return revenue, expanses, tax_rate, error
	}
	fmt.Print("Tax rate: ")
	fmt.Scan(&tax_rate)
	if tax_rate <= 0 {
		error := errors.New("Tax rate not negative and greaer than 0")
		return revenue, expanses, tax_rate, error
	}
	return revenue, expanses, tax_rate, nil
}
func calculateFinancials(revenue float64, expanses float64, tax_rate float64) (float64, float64, float64) {
	ebt := revenue - expanses
	var eat = ebt - ebt*tax_rate/100
	var ratio = ebt / eat
	return ebt, eat, ratio
}
