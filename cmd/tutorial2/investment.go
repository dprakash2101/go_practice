package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate = 2.5
	var investmentAmount = 100000
	var expectedIntrestRate = 7.5
	var years = 6
	var futureValue = float64(investmentAmount) * math.Pow((1+expectedIntrestRate/100), float64(years))
	var futureRealValue = futureValue / math.Pow((1+inflationRate/100), float64(years))
	fmt.Println("Future Value:", futureValue)
	fmt.Println("Inflation adjusted value", futureRealValue)
	/*

		Here ay line 12 we are converting investment amount and years because go is type safe will not allow addition between two different data types
		Below is how you can define datatypes.
	*/
	var investmentAmount1 float64 = 100000 //Here we defined as float so no need to convert to type.
	var years1 float64 = 10
	var futureValue2 = investmentAmount1 * math.Pow((1+expectedIntrestRate/100), years1)
	fmt.Println("Future Values2:", futureValue2)

	/*
		Below is how you will get input from user.
	*/
	var (
		investmentAmount3    float64
		years3               float64
		expectedIntrestRate3 float64
		futureValue3         float64
		futureRealValue3     float64
		inflationRate3       float64
	)
	futureValue3 = investmentAmount3 * math.Pow((1+expectedIntrestRate3/100), years3)
	futureRealValue3 = futureValue3 / math.Pow((1+inflationRate3), years3)
	fmt.Print("Enter investment amount: ")
	fmt.Scanln(&investmentAmount3)

	fmt.Print("Enter number of years: ")
	fmt.Scanln(&years3)

	fmt.Print("Enter expected interest rate (%): ")
	fmt.Scanln(&expectedIntrestRate3)

	fmt.Print("Enter inflation rate (%): ")
	fmt.Scanln(&inflationRate3)

	futureValue3 = investmentAmount3 * math.Pow((1+expectedIntrestRate3/100), years3)
	futureRealValue3 = futureValue3 / math.Pow((1+inflationRate3/100), years3)

	fmt.Println("Future Value (user input):", futureValue3)
	fmt.Println("Inflation adjusted value (user input):", futureRealValue3)

}
