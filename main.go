// Package main implements a solver for Advent of Code 2024 Day 1.
// It calculates the total distance between sorted lists (Part 1) and
// a similarity score based on frequency counts (Part 2).
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const (
	// LogFilePath is the path to the log file for structured logging
	LogFilePath = "/tmp/glog"
	// UsageMessage is displayed when the program is invoked incorrectly
	UsageMessage = "Usage: advent-solver <input-file>"
)

func main() {
	// Setup logging with secure file permissions (owner read/write only)
	logFile, err := os.OpenFile(LogFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		log.Error().Err(err).Msg("Failed to open log file")
		fmt.Fprintf(os.Stderr, "Failed to open log file: %v\n", err)
		os.Exit(1)
	}
	defer logFile.Close()

	log.Logger = zerolog.New(logFile).With().Timestamp().Logger()

	log.Info().Msg("Starting Advent of Code Day 1 solver")

	if len(os.Args) < 2 {
		fmt.Println(UsageMessage)
		os.Exit(1)
	}

	inputFile := os.Args[1]
	log.Info().Str("input_file", inputFile).Msg("Reading input file")

	leftList, rightList, err := readInput(inputFile)
	if err != nil {
		log.Error().Err(err).Msg("Failed to read input file")
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	log.Info().Int("left_count", len(leftList)).Int("right_count", len(rightList)).Msg("Parsed input lists")

	// Part 1: Calculate total distance
	part1Result := solvePart1(leftList, rightList)
	log.Info().Int("total_distance", part1Result).Msg("Part 1 solved")
	fmt.Printf("Part 1 - Total Distance: %d\n", part1Result)

	// Part 2: Calculate similarity score
	part2Result := solvePart2(leftList, rightList)
	log.Info().Int("similarity_score", part2Result).Msg("Part 2 solved")
	fmt.Printf("Part 2 - Similarity Score: %d\n", part2Result)

	log.Info().Msg("Advent of Code Day 1 solver completed successfully")
}

// readInput reads the input file and returns two lists of integers
func readInput(filename string) ([]int, []int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	var leftList, rightList []int
	scanner := bufio.NewScanner(file)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 2 {
			log.Warn().Int("line_number", lineNum).Str("line", line).Msg("Skipping line with unexpected format")
			continue
		}

		left, err := strconv.Atoi(fields[0])
		if err != nil {
			return nil, nil, fmt.Errorf("invalid number on line %d: %v", lineNum, err)
		}

		right, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, nil, fmt.Errorf("invalid number on line %d: %v", lineNum, err)
		}

		leftList = append(leftList, left)
		rightList = append(rightList, right)
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, err
	}

	return leftList, rightList, nil
}

// solvePart1 calculates the total distance between sorted lists
func solvePart1(leftList, rightList []int) int {
	log.Info().Msg("Solving Part 1: calculating total distance")

	// Create copies to avoid modifying original lists
	left := make([]int, len(leftList))
	right := make([]int, len(rightList))
	copy(left, leftList)
	copy(right, rightList)

	// Sort both lists
	sort.Ints(left)
	sort.Ints(right)

	log.Debug().Msg("Lists sorted")

	// Calculate sum of absolute differences
	totalDistance := 0
	for i := 0; i < len(left); i++ {
		distance := abs(left[i] - right[i])
		totalDistance += distance
	}

	return totalDistance
}

// solvePart2 calculates the similarity score
func solvePart2(leftList, rightList []int) int {
	log.Info().Msg("Solving Part 2: calculating similarity score")

	// Count occurrences of each number in the right list
	rightCounts := make(map[int]int)
	for _, num := range rightList {
		rightCounts[num]++
	}

	log.Debug().Int("unique_numbers_in_right", len(rightCounts)).Msg("Built frequency map for right list")

	// Calculate similarity score
	similarityScore := 0
	for _, num := range leftList {
		count := rightCounts[num]
		similarityScore += num * count
	}

	return similarityScore
}

// abs returns the absolute value of an integer
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
