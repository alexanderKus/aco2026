package main

import (
	_ "fmt"
	"strconv"
	"strings"
)

var POS = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func day02Part1(input string) (string, error) {
	input = strings.TrimSpace(input)
	input = strings.ReplaceAll(input, "\n", "")
	c := 0
	total := 0

	for i := 0; i < len(input); i++ {
		t := POS[input[i]]
		d := calculateDistance(c, t)
		total += d
		c = t
	}

	return strconv.Itoa(total), nil
}

func day02Part2(input string) (string, error) {
	input = strings.TrimSpace(input)
	counts := make(map[byte]int)
	for i := 0; i < len(input); i++ {
		counts[input[i]]++
	}
	c := POS['r']
	total := 0
	order := "rvbgyo"
	for i := 0; i < len(order); i++ {
		color := order[i]
		count := counts[color]
		if count == 0 {
			continue
		}
		t := POS[color]
		total += calculateDistance(c, t)
		total += (count - 1) * 6
		c = t
	}
	return strconv.Itoa(total), nil
}

func calculateDistance(c int, t int) int {
	d := t - c
	if d <= 0 {
		d += 6
	}
	return d
}
