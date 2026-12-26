package main

import (
	"strconv"
	"strings"
)

func day04Part1(input string) (string, error) {
	total := 0
	for _, barcode := range strings.Fields(input) {
		total += minInstructions(barcode)
	}
	return strconv.Itoa(total), nil
}

func minInstructions(barcode string) int {
	// All known colors printed by the same instruction must agree.
periods:
	for period := 1; period < len(barcode); period++ {
		for offset := 0; offset < period; offset++ {
			color := byte('?')
			for i := offset; i < len(barcode); i += period {
				if barcode[i] == '?' {
					continue
				}
				if color != '?' && color != barcode[i] {
					continue periods
				}
				color = barcode[i]
			}
		}
		return period
	}
	return len(barcode)
}

func day04Part2(input string) (string, error) {
	barcode := strings.Join(strings.Fields(input), "")
	return strconv.Itoa(minInstructions(barcode)), nil
}
