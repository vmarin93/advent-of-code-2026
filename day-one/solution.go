package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

func main() {
	fileName := "input.txt"
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatalf("Unable to open file %q: %v ", fileName, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	counts := map[string]int{}
	for scanner.Scan() {
		counts[scanner.Text()]++
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Scanner failed to scan: %v", err)
	}

	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}

	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Compare(counts[b], counts[a])
	})

	if err := partOne(keys[:3]); err != nil {
		log.Fatalf("partOne failed: %v", err)
	}
	if err := partTwo(keys[len(keys)-3:]); err != nil {
		log.Fatalf("partTwo failed: %v", err)
	}
}

func partOne(ids []string) error {
	result, err := multiplyIDs(ids)
	if err != nil {
		return err
	}
	fmt.Printf("The result for part 1 of the puzzle is: %d\n", result)

	return nil
}

func partTwo(ids []string) error {
	result, err := multiplyIDs(ids)
	if err != nil {
		return err
	}
	fmt.Printf("The result for part 2 of the puzzle is: %d\n", result)

	return nil
}

func multiplyIDs(ids []string) (int, error) {
	result := 1
	for _, id := range ids {
		num, err := strconv.Atoi(id)
		if err != nil {
			return 0, fmt.Errorf("failed to convert string to int with Atoi: %v", err)
		}
		result *= num
	}

	return result, nil
}
