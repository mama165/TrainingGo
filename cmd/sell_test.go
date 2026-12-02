package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

var originalSells = []Sell{
	{product: "A", amount: 100, day: 1},
	{product: "B", amount: 200, day: 1},
	{product: "C", amount: 300, day: 2},
	{product: "B", amount: 200, day: 3},
	{product: "A", amount: 300, day: 4},
	{product: "E", amount: 300, day: 4},
}

func Test_Total_Sell(t *testing.T) {
	ass := require.New(t)

	result := Total(originalSells)
	expected := map[string]int64{
		"A": 400,
		"B": 400,
		"C": 300,
		"E": 300,
	}
	ass.Equal(expected, result)

	for p, t := range result {
		fmt.Printf("product : %s, total : %d\n", p, t)
	}
}

func Test_Most_Sell(t *testing.T) {
	ass := require.New(t)

	to := Total(originalSells)
	product := mostSell(to)
	ass.NotNil(product)
	ass.Equal("A", *product)
	fmt.Println("Most sell product : ", *product)
}

func Test_Distinct_Sells(t *testing.T) {
	ass := require.New(t)
	di := distinct(originalSells)
	expected := []string{"A", "B", "C", "E"}
	ass.ElementsMatch(expected, di)

	for _, d := range di {
		fmt.Println("distinct product :", d)
	}
}

func Test_Add_Sell(t *testing.T) {
	ass := require.New(t)
	sell := Sell{product: "C", amount: 300, day: 2}
	addedSells := addSell(originalSells, sell)
	expected := []Sell{
		{product: "A", amount: 100, day: 1},
		{product: "B", amount: 200, day: 1},
		{product: "C", amount: 300, day: 2},
		{product: "B", amount: 200, day: 3},
		{product: "A", amount: 300, day: 4},
		{product: "E", amount: 300, day: 4},
		{product: "C", amount: 300, day: 2},
	}
	ass.Equal(expected, addedSells)
	printSells(addedSells)
}

func Test_Sells_Of_Days(t *testing.T) {
	ass := require.New(t)
	result := sellsOfDay(originalSells, 1)
	expected := []Sell{
		{product: "A", amount: 100, day: 1},
		{product: "B", amount: 200, day: 1},
	}
	ass.Equal(expected, result)
}

func Test_Sorted_Sells(t *testing.T) {
	ass := require.New(t)
	sortedSlice := make([]Sell, len(originalSells))
	copy(sortedSlice, originalSells)
	sortByAmount(sortedSlice)
	expected := []Sell{
		{product: "C", amount: 300, day: 2},
		{product: "A", amount: 300, day: 4},
		{product: "E", amount: 300, day: 4},
		{product: "B", amount: 200, day: 1},
		{product: "B", amount: 200, day: 3},
		{product: "A", amount: 100, day: 1},
	}
	ass.Equal(expected, sortedSlice)
}
