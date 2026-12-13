package main

import (
	"fmt"
	"math"
)

func investment_calculator() {
	const inflationRate float64 = 2.5
	//fmt.Print("Test")
	//var investmentAmount float64 = 1000
	var investmentAmount, years float64 = 1000, 10
	expectedReturnRate := 5.5
	//var years float64 = 10

	fmt.Print("Investment amount: ")
	fmt.Scan(&investmentAmount)
	fmt.Print("Years: ")
	fmt.Scan(&years)
	fmt.Print("Expected return rate: ")
	fmt.Scan(&expectedReturnRate)
	//fmt.Print("Inflation rate: ")

	//var futureValue = float64(investmentAmount) * math.Pow((1+expectedReturnRate/100), float64(years))
	futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	//fmt.Println("Future value: ", futureValue)
	formatedFV := fmt.Sprintf("Future value: %.2f\n", futureValue)
	//fmt.Printf("Future value: %.2f\n", futureValue)
	fmt.Print(formatedFV)
	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)
	fmt.Println("Future real value: ", futureRealValue)

}
