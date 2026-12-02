package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

var errUnsolved = errors.New("solution not implemented")

type solver func(input string) (string, error)

var days = [...][2]solver{
	{day01Part1, day01Part2},
	{day02Part1, day02Part2},
	{day03Part1, day03Part2},
	{day04Part1, day04Part2},
	{day05Part1, day05Part2},
	{day06Part1, day06Part2},
	{day07Part1, day07Part2},
	{day08Part1, day08Part2},
	{day09Part1, day09Part2},
	{day10Part1, day10Part2},
	{day11Part1, day11Part2},
	{day12Part1, day12Part2},
}

func main() {
	day := flag.Int("day", 1, fmt.Sprintf("puzzle day (1–%d)", len(days)))
	part := flag.Int("part", 1, "puzzle part (1 or 2)")
	inputPath := flag.String("input", "", "path to input (defaults to inputs/dayNN.txt)")
	flag.Parse()

	answer, err := solve(*day, *part, *inputPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(answer)
}

func solve(day, part int, inputPath string) (string, error) {
	if day < 1 || day > len(days) {
		return "", fmt.Errorf("day must be between 1 and %d", len(days))
	}
	if part != 1 && part != 2 {
		return "", fmt.Errorf("part must be 1 or 2")
	}
	if inputPath == "" {
		inputPath = fmt.Sprintf("inputs/day%02d.txt", day)
	}

	input, err := os.ReadFile(inputPath)
	if err != nil {
		return "", fmt.Errorf("read puzzle input: %w", err)
	}

	answer, err := days[day-1][part-1](string(input))
	if err != nil {
		return "", fmt.Errorf("day %02d part %d: %w", day, part, err)
	}
	return answer, nil
}
