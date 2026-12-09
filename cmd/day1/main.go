package main

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {

	ids, err := readFileInput("cmd/day1/day1a.txt")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("result day 1 part 1", topThreeProduct(ids, false))
	fmt.Println("result day 1 part 1", topThreeProduct(ids, true))
}

func topThreeProduct(input []int, reverse bool) (result int) {
	counter := make(map[int]int)
	descSort := func(b, a int) int {
		return cmp.Compare(counter[a], counter[b])
	}
	ascSort := func(a, b int) int {
		return cmp.Compare(counter[a], counter[b])
	}

	for _, id := range input {
		counter[id]++
	}

	keys := slices.Collect(maps.Keys(counter))
	if reverse {
		slices.SortFunc(keys, ascSort)
	} else {
		slices.SortFunc(keys, descSort)
	}

	result = 1
	for i := 0; i <= 2; i++ {
		result *= keys[i]
		fmt.Println(keys[i], counter[keys[i]])
	}

	return
}

func readFileInput(file string) ([]int, error) {
	fp, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer fp.Close()

	reader := bufio.NewReader(fp)

	var numbers []int
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		line = strings.TrimSuffix(line, "\n")
		num, err := strconv.Atoi(line)
		if err != nil {

			return nil, err
		}

		numbers = append(numbers, num)
	}

	return numbers, nil
}
