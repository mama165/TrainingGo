package main

func main() {

}

func hasUnique(ids []int64) bool {
	m := make(map[int64]struct{})
	for _, id := range ids {
		if _, ok := m[id]; !ok {
			m[id] = struct{}{}
			continue
		}
		return false
	}
	return true
}

func countOccurrences(values []string) map[string]int64 {
	m := make(map[string]int64)
	for _, v := range values {
		if _, ok := m[v]; ok {
			m[v]++
			continue
		}
		m[v] = 1
	}
	return m
}
