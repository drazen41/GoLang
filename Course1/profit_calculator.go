package main

import "fmt"

func profit_calculator() {
	//fmt.Print("Profit")
	var revenue, expanses, tax_rate float64

	fmt.Print("Revenue: ")
	fmt.Scan(&revenue)
	fmt.Print("Expenses: ")
	fmt.Scan(&expanses)
	fmt.Print("Tax rate: ")
	fmt.Scan(&tax_rate)

	ebt := revenue - expanses
	var eat = ebt - ebt*tax_rate/100
	var ratio = ebt / eat
	fmt.Println("EBT: ", ebt)
	fmt.Println("EAT: ", eat)
	fmt.Println("Ratio: ", ratio)

}
