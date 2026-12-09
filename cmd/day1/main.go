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
	result1a := day1a(ids)
	fmt.Println("result day 1 part 1", result1a)
}

func day1a(input []int) (result int) {
	counter := make(map[int]int)
	for _, id := range input {
		counter[id]++
	}

	keys := slices.Collect(maps.Keys(counter))
	slices.SortFunc(keys, func(b, a int) int {
		return cmp.Compare(counter[a], counter[b])
	})

	product := 1
	for i := 0; i <= 2; i++ {
		product *= keys[i]
		fmt.Println(keys[i], counter[keys[i]])
	}
	return product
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
