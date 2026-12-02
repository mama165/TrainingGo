package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Total_Sell(t *testing.T) {
	ass := require.New(t)
	originalSells := buildSell()
	result := Total(originalSells)

	expected := map[string]int64{
		"A": 400,
		"B": 400,
		"C": 300,
		"E": 300,
	}
	ass.Equal(expected, result)
}

func Test_Most_Sell(t *testing.T) {
	ass := require.New(t)

	actual1 := map[string]int64{
		"A": 400,
		"B": 400,
		"C": 300,
		"E": 300,
	}

	actual2 := map[string]int64{
		"A": 400,
		"C": 100,
		"B": 500,
		"E": 500,
	}

	table := []struct {
		product string
		total   map[string]int64
	}{{
		product: "A",
		total: map[string]int64{
			"A": 400,
			"B": 400,
			"C": 300,
			"E": 300,
		},
	},
		{
			product: "B",
			total: map[string]int64{
				"A": 400,
				"C": 100,
				"B": 500,
				"E": 500,
			},
		},
	}

	for _, t := range table {
		actual := mostSell(t.total)
		ass.NotNil(actual)
		ass.Equal(t.product, *actual)

	}

	product1 := mostSell(actual1)
	product2 := mostSell(actual2)
	ass.NotNil(product1)
	ass.NotNil(product2)
	ass.Equal("A", *product1)
	ass.Equal("B", *product2)
}

func Test_Distinct_Sells(t *testing.T) {
	ass := require.New(t)
	unorderedSells := []Sell{
		{product: "C", amount: 300, day: 2},
		{product: "E", amount: 300, day: 4},
		{product: "A", amount: 100, day: 4},
		{product: "B", amount: 200, day: 1},
		{product: "A", amount: 300, day: 4},
		{product: "D", amount: 200, day: 1},
		{product: "E", amount: 300, day: 3},
	}
	expected := []string{"C", "E", "A", "B", "D"}
	di := distinct(unorderedSells)
	ass.Equal(expected, di)
}

func Test_Apply_Discount(t *testing.T) {
	ass := require.New(t)
	sells := buildSell()

	afterDiscountSells := applyDiscount(sells, 10)

	expected := []Sell{
		{product: "A", amount: 90, day: 1},
		{product: "B", amount: 180, day: 1},
		{product: "C", amount: 270, day: 2},
		{product: "B", amount: 180, day: 3},
		{product: "A", amount: 270, day: 4},
		{product: "E", amount: 270, day: 4},
	}

	ass.Equal(expected, afterDiscountSells)

}

func Test_Add_Sell(t *testing.T) {
	ass := require.New(t)

	sell := Sell{product: "C", amount: 300, day: 2}
	originalSells := buildSell()
	originalSize := len(originalSells)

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

	ass.Len(originalSells, originalSize)
	ass.Len(expected, originalSize+1)
	ass.Equal(expected, addedSells)
}

func Test_Sells_Of_Days(t *testing.T) {
	ass := require.New(t)
	originalSells := buildSell()
	result := sellsOfDay(originalSells, 1)
	expected := []Sell{
		{product: "A", amount: 100, day: 1},
		{product: "B", amount: 200, day: 1},
	}
	ass.Equal(expected, result)
}

func Test_Sorted_Sells(t *testing.T) {
	ass := require.New(t)
	originalSells := buildSell()
	copySell := make([]Sell, len(originalSells))
	copy(copySell, originalSells)
	sortedSells := sortByAmount(originalSells)
	expected := []Sell{
		{product: "C", amount: 300, day: 2},
		{product: "A", amount: 300, day: 4},
		{product: "E", amount: 300, day: 4},
		{product: "B", amount: 200, day: 1},
		{product: "B", amount: 200, day: 3},
		{product: "A", amount: 100, day: 1},
	}

	// Then the original has not changed
	ass.Equal(originalSells, copySell)
	// Then sortedSell has the same size as the original
	ass.Len(sortedSells, len(originalSells))
	// Then the slice is sorted as expected
	ass.Equal(expected, sortedSells)
}

func buildSell() []Sell {
	return []Sell{
		{product: "A", amount: 100, day: 1},
		{product: "B", amount: 200, day: 1},
		{product: "C", amount: 300, day: 2},
		{product: "B", amount: 200, day: 3},
		{product: "A", amount: 300, day: 4},
		{product: "E", amount: 300, day: 4},
	}
}
