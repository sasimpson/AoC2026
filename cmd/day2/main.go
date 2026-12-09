package main

import (
	"bufio"
	"io"
	"iter"
	"log"
	"os"
	"strings"
)

func main() {
	var err error
	program, err := readFileData("cmd/day2/day2a.txt")
	if err != nil {
		log.Fatal(err)
	}
	dist := runProgram(program)
	log.Printf("distance: %d", dist)

}

func runProgram(program string) int {
	lastPos := "r"
	var distance int
	for _, i := range program {
		c := string(i)
		dist := getDistance(c, lastPos)
		lastPos = c
		distance += dist
	}
	return distance
}

// getDistance between a start waypoint and the commanded waypoint.
func getDistance(c, start string) int {
	var dist int
	for waypoint := range waypointIter(start) {
		if waypoint == c {
			dist++
			break
		}
		dist++
	}
	return dist
}

// waypointIter returns an infinite sequence that cycles through the
// characters of "roygbv", beginning with the waypoint after start
// (so a start of "r" yields "o" first, and "v" wraps to "r"). If start is
// empty or not one of the waypoints, the sequence begins at "r". Callers
// must break out of the range loop.
func waypointIter(start string) iter.Seq[string] {
	const waypoints = "roygbv"
	idx := -1
	if start != "" {
		idx = strings.Index(waypoints, start)
	}
	first := (idx + 1) % len(waypoints)
	return func(yield func(string) bool) {
		for i := first; ; {
			if !yield(string(waypoints[i])) {
				return
			}
			i = (i + 1) % len(waypoints)
		}
	}
}

func readFileData(file string) (string, error) {
	fp, err := os.Open(file)
	if err != nil {
		log.Fatal(err)
	}
	defer fp.Close()

	reader := bufio.NewReader(fp)

	var lines string
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				line = strings.TrimSuffix(line, "\n")
				lines += line
				break
			}
			return "", err
		}
		line = strings.TrimSuffix(line, "\n")
		lines += line
	}
	return lines, nil
}
