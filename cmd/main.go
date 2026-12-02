package main

import (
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
	addedSell := make([]Sell, len(sells))
	copy(addedSell, sells)
	return append(addedSell, sell)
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
	sortedSlice := make([]Sell, len(sells))
	copy(sortedSlice, sells)
	sort.SliceStable(sortedSlice, func(i, j int) bool {
		return sortedSlice[i].amount > sortedSlice[j].amount
	})
	return sortedSlice
}

func main() {

}
