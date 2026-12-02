package main

import (
	"fmt"
	"sort"
	"strings"
)

type Sell struct {
	product string
	amount  int64
	day     int
}

func Total(sells []Sell) map[string]int64 {
	mapOfSells := make(map[string]int64, len(sells))
	for _, sell := range sells {
		if amount, ok := mapOfSells[sell.product]; ok {
			mapOfSells[sell.product] = amount + sell.amount
			continue
		}
		mapOfSells[sell.product] = sell.amount
	}
	return mapOfSells
}

func mostSell(all map[string]int64) *string {
	if len(all) == 0 {
		return nil
	}
	var tmp int64
	best := ""
	for product, amount := range all {
		if amount > tmp {
			tmp = amount
			best = product
			continue
		}
		if amount == tmp {
			if strings.Compare(product, best) < 0 {
				best = product
			}
		}
	}
	return &best
}

func distinct(sells []Sell) []string {
	m := make(map[string]struct{})
	tab := make([]string, 0)
	for _, sell := range sells {
		if _, ok := m[sell.product]; !ok {
			tab = append(tab, sell.product)
			m[sell.product] = struct{}{}
		}
	}
	return tab
}

func applyDiscount(sells []Sell, percent int64) []Sell {
	tab := make([]Sell, len(sells))
	for i, s := range sells {
		s.amount -= s.amount * percent / 100
		tab[i] = s
	}
	return tab
}

func addSell(sells []Sell, sell Sell) []Sell {
	return append(sells, sell)
}

func sellsOfDay(sells []Sell, day int) []Sell {
	tab := make([]Sell, 0)
	for _, sell := range sells {
		if sell.day == day {
			tab = append(tab, sell)
		}
	}
	return tab
}

func sortByAmount(sells []Sell) []Sell {
	sort.SliceStable(sells, func(i, j int) bool {
		return sells[i].amount > sells[j].amount
	})
	return sells
}

func main() {
	originalSells := []Sell{
		{product: "A", amount: 100, day: 1},
		{product: "B", amount: 200, day: 1},
		{product: "C", amount: 300, day: 2},
		{product: "B", amount: 200, day: 3},
		{product: "A", amount: 300, day: 4},
		{product: "E", amount: 300, day: 4},
	}
	to := Total(originalSells)

	for p, t := range to {
		fmt.Printf("product : %s, total : %d\n", p, t)
	}

	product := mostSell(to)
	if product != nil {
		fmt.Println("Most sell product : ", *product)
	}
	di := distinct(originalSells)
	for _, d := range di {
		fmt.Println("distinct product :", d)
	}
	/*	for _, s := range originalSells {
		fmt.Printf("product amount before discount : %s, new amount : %d\n", s.product, s.amount)
	}*/
	discounts := applyDiscount(originalSells, 10)
	for _, d := range discounts {
		fmt.Printf("product amount after discount : %s, new amount : %d\n", d.product, d.amount)
	}

	beforeAddingSells := []Sell{
		{product: "A", amount: 100, day: 1},
		{product: "B", amount: 200, day: 1}}
	addedSells := addSell(beforeAddingSells, Sell{product: "C", amount: 300, day: 2})

	printSells(addedSells)

	for _, d := range sellsOfDay(originalSells, 1) {
		fmt.Printf("product amount after discount : %s, new amount : %d\n", d.product, d.amount)
	}

	sortedSlice := make([]Sell, len(originalSells))
	copy(sortedSlice, originalSells)
	sortByAmount(sortedSlice)

	// Before sorting
	for _, d := range originalSells {
		fmt.Println("original product : ", d.product)
	}

	// After sorting
	for _, d := range sortedSlice {
		fmt.Println("sorted product : ", d.product)
	}
}

func printSells(sells []Sell) {
	for _, s := range sells {
		fmt.Printf("products : %s, amount : %d\n", s.product, s.amount)
	}
}
