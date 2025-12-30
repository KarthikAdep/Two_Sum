package main

import "fmt"

func main() {
	ar := []int{0, -1, 2, -3, 1}
	target := -2
	mp := map[int]int{}

	for i, x := range ar {
		y := target - x
		if j, ok := mp[y]; ok {
			fmt.Printf("Index's: %d and %d, Values: %d and %d\n", j, i, ar[j], ar[i])
			return
		}
		mp[x] = i
	}
}