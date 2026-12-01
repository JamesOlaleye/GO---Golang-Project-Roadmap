package main

import "fmt"

 func main() {
	var revenue float64
	var expenses float64
	var taxRate float64

//  fmt.Print("Revenue: ")
outputText("Revenue: ")
 fmt.Scan(&revenue)

//  fmt.Print("Expenses: ")
outputText("Expenses: ")
 fmt.Scan(&expenses)

//  fmt.Print("Tax Rate: ")
outputText("Tax Rate: ")
 fmt.Scan(&taxRate)

 ebt := revenue - expenses
 profit := ebt * (1 - taxRate/100)
 ratio := ebt / profit

//  fmt.Println(ebt)
//  fmt.Println(profit)
//  fmt.Println(ratio)
//  fmt.Println("Expenses Before Tax:", ebt)
// fmt.Printf("Expenses Before Tax: %v\nProfit: %v\nRatio: %v", ebt, profit, ratio)
//  fmt.Println("Profit:", profit)
//  fmt.Println("Ratio:", ratio)

// formattedEbt := fmt.Sprintf("Expenses Before Tax: %.1f\n", ebt)
// formattedProfit := fmt.Sprintf("Profit: %.1f\n", profit)
// formatedRatio := fmt.Sprintf("Ratio: %.1f", ratio)
// fmt.Print(formattedEbt, formattedProfit, formatedRatio)

 fmt.Printf(`Expenses Before Tax: %.1f
 Profit: %.1f
 Ratio: %.1f`, ebt,profit, ratio)
 } 

func outputText(text string) {
	fmt.Print(text)
}