package day1

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

func getIndexOfMax(nums []int) int {

	maxIndex := 0
	maxValue := nums[0]

	for i, v := range nums {
		if v > maxValue {
			maxValue = v
			maxIndex = i
		}
	}

	return maxIndex
}

func Solve2(inputFile string) {

	f, err := os.Open(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	ids := make(map[string]int)
	var leastThree []string

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		id := scanner.Text()
		ids[id]++
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	for id, c := range ids {

		fmt.Printf("%s: %d\n", id, c)
		if len(leastThree) < 3 {
			leastThree = append(leastThree, id)
		} else if !slices.Contains(leastThree, id) {

			maxI := 0
			maxV := ids[leastThree[maxI]]

			for i, tId := range leastThree {
				if ids[tId] > maxV {
					maxV = ids[tId]
					maxI = i
				}
			}

			if c < maxV {
				leastThree[maxI] = id
			}
		}
	}

	res := 1
	for _, id := range leastThree {
		i, _ := strconv.Atoi(id)
		res *= i
	}

	fmt.Printf("Result: %d\n", res)
}

func Solve(inputFile string) {

	f, err := os.Open(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	ids := make(map[string]int)
	topThree := make([]string, 3)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		id := scanner.Text()
		ids[id]++

		if len(topThree) < 3 {
			topThree = append(topThree, id)
		} else if !slices.Contains(topThree, id) {
			for i, tId := range topThree {
				if ids[id] > ids[tId] {
					topThree[i] = id
					break
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	res := 1
	for _, id := range topThree {
		fmt.Printf("%s: %d\n", id, ids[id])
		i, _ := strconv.Atoi(id)
		res *= i
	}

	fmt.Printf("Result: %d\n", res)
}
