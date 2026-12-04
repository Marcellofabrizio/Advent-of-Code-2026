package day2

import (
	"fmt"
	"os"
	"strings"
)

var mWaypoints = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func Solve2(inputFile string) {

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	orders := strings.Split(strings.ReplaceAll(string(data), "\n", ""), "")
	orderCounts := make(map[string]int)

	for _, order := range orders {
		orderCounts[order] += 1
	}

	curr := "r"
	res := 0

	for i := range orders {
		highestDist := 0
		var candOrder string
		for order, c := range orderCounts {
			if c == 0 {
				continue
			}

			dist := mWaypoints[order] - mWaypoints[curr]

			if dist < 1 {
				dist += 6
			}

			if dist >= highestDist {
				highestDist = dist
				candOrder = order
			}
		}

		orderCounts[candOrder] -= 1
		// fmt.Printf("Order was %s but a better candidate was found: %s with dist %d\n", orders[i], candOrder, highestDist)
		res += highestDist

		if candOrder != orders[i] {
			var candIdx int
			for j := i + 1; j < len(orders); j++ {
				if orders[j] == candOrder {
					candIdx = j
					break
				}
			}

			orders[candIdx] = orders[i]
			orders[i] = candOrder
		}

		curr = candOrder
		// fmt.Println(orders)
	}
	fmt.Printf("Result: %d\n", res)
}

func Solve(inputFile string) {

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	orders := strings.Split(strings.ReplaceAll(string(data), "\n", ""), "")
	fmt.Println(orders)

	curr := "r"
	res := 0

	for _, order := range orders {

		fmt.Printf("Currently at %s and moving to %s\n", curr, order)

		diff := mWaypoints[order] - mWaypoints[curr]
		fmt.Printf("The diff between them is: %d\n", diff)
		curr = order

		if diff < 1 {
			diff += 6
		}

		fmt.Printf("Moving: %d\n", diff)
		res += diff
	}

	fmt.Println(res)
}
