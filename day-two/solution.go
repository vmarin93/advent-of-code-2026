package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	fileName := "input.txt"
	waypoints, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatalf("failed to read file: %v", err)
	}

	waypointsString := strings.TrimSpace(string(waypoints))

	partOne(waypointsString)
	partTwo(waypointsString)
}

func partOne(waypointsString string) {
	totalDistance := computeTotalDistance(waypointsString)

	fmt.Printf("The result for part 1 of the puzzle is: %d\n", totalDistance)
}

func partTwo(waypointsString string) {
	buckets := map[rune]int{}

	for _, key := range waypointsString {
		buckets[key]++
	}

	var builder strings.Builder
	builder.Grow(len(waypointsString))
	for _, key := range []rune{'r', 'v', 'b', 'g', 'y', 'o'} {
		builder.WriteString(strings.Repeat(string(key), buckets[key]))
	}
	sortedWaypoints := builder.String()

	totalDistance := computeTotalDistance(sortedWaypoints)

	fmt.Printf("The result for part 2 of the puzzle is: %d\n", totalDistance)
}

func computeTotalDistance(waypointsString string) int {
	positions := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	ringSize := len(positions)

	totalDistance := 0
	prevPosition := 0
	for _, key := range waypointsString {
		currPosition, ok := positions[key]
		if !ok {
			continue
		}
		distance := ((currPosition - prevPosition) + ringSize) % ringSize
		if distance == 0 {
			distance = ringSize
		}
		totalDistance += distance
		prevPosition = currPosition
	}

	return totalDistance
}
