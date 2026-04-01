package main

import (
	"fmt"
	"math/rand"
)

type card struct {
}

type deck struct {
}
type dealer struct {
}
type player struct {
}

func (c card) Identifier(a int) {
	b := a - ((a-1)/13)*13
	switch (a - 1) / 13 {
	case 0:
		// heart
		break

	case 1:
		// diamond
		break

	case 2:
		// club
		break

	case 3:
		// spade
		break
	}

}

func main() {
	fmt.Println("WELCOME TO SATTA BAZAAR LAS VEGAS MF")
	arr := [4]int{1, 2, 3, 4}
	// 1 heart
	// 2 diamond
	// 3 club
	// 4 spade
	a := make([]int, 52)
	for h := 1; h < 53; h++ {
		a[h] = h
	}

	rand.Shuffle(len(a), func(i, j int) {
		a[i], a[j] = a[j], a[i]
	})

}
