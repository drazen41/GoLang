package main

import "fmt"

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
	revenue, expanses, tax_rate = getUserInput()
	/*
		ebt := revenue - expanses
		var eat = ebt - ebt*tax_rate/100
		var ratio = ebt / eat
	*/
	ebt, eat, ratio := calculateFinancials(revenue, expanses, tax_rate)

	fmt.Printf("EBT: %.2f\n", ebt)
	fmt.Printf("EAT: %.2f\n", eat)
	fmt.Printf("Ratio: %.2f\n", ratio)

}
func getUserInput() (float64, float64, float64) {
	fmt.Print("Revenue: ")
	var revenue float64
	fmt.Scan(&revenue)
	fmt.Print("Expenses: ")
	var expanses float64
	fmt.Scan(&expanses)
	fmt.Print("Tax rate: ")
	var tax_rate float64
	fmt.Scan(&tax_rate)
	return revenue, expanses, tax_rate
}
func calculateFinancials(revenue float64, expanses float64, tax_rate float64) (float64, float64, float64) {
	ebt := revenue - expanses
	var eat = ebt - ebt*tax_rate/100
	var ratio = ebt / eat
	return ebt, eat, ratio
}
