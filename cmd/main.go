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
